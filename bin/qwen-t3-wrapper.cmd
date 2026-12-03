@echo off & setlocal & (where python >nul 2>nul && (python -x "%~f0" %* & exit /b %errorlevel%) || (py -3 -x "%~f0" %* & exit /b %errorlevel%))
#!/usr/bin/env python3
import argparse
import copy
import json
import os
import shutil
import subprocess
import sys
import tempfile
import urllib.parse
from pathlib import Path

T3CODE_HOME = Path(os.environ.get("T3CODE_HOME", Path.home() / ".t3"))
T3_SETTINGS_PATH = T3CODE_HOME / "userdata" / "settings.json"
SERVICE_ENV_PATH = T3CODE_HOME / "service.env"

WRAPPER_BASENAME = "qwen-t3-wrapper"
CANDIDATE_INSTANCE_IDS = ("acpRegistry_qwen", "qwen-code", "qwen")
UTILITY_COMMANDS = frozenset({
    "--version",
    "-v",
    "--help",
    "-h",
    "help",
})


def env_bool(env: dict[str, str], keys: tuple[str, ...], default: bool) -> bool:
    for key in keys:
        val = env.get(key, "").strip().lower()
        if val in ("1", "true", "yes", "on"):
            return True
        if val in ("0", "false", "no", "off"):
            return False
    return default


def env_first(env: dict[str, str], keys: tuple[str, ...]) -> str:
    for key in keys:
        val = env.get(key, "").strip()
        if val:
            return val
    return ""


def read_json_dict(path: Path) -> dict:
    if not path.exists():
        return {}
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
        return data if isinstance(data, dict) else {}
    except Exception:
        return {}


def parse_env_file(path: Path) -> dict[str, str]:
    values: dict[str, str] = {}
    if not path.exists():
        return values
    try:
        lines = path.read_text(encoding="utf-8").splitlines()
    except Exception:
        return values
    for raw_line in lines:
        line = raw_line.strip()
        if not line or line.startswith("#") or "=" not in line:
            continue
        k, v = line.split("=", 1)
        key = k.strip()
        val = v.strip()
        if (val.startswith('"') and val.endswith('"')) or (val.startswith("'") and val.endswith("'")):
            val = val[1:-1]
        if key and val:
            values[key] = val
    return values


def find_t3_instance(t3_settings: dict, explicit_id: str) -> dict:
    instances = t3_settings.get("providerInstances", {})
    if not isinstance(instances, dict):
        return {}
    if explicit_id and isinstance(instances.get(explicit_id), dict):
        return instances[explicit_id]
    for cid in CANDIDATE_INSTANCE_IDS:
        if isinstance(instances.get(cid), dict):
            return instances[cid]
    for inst in instances.values():
        if not isinstance(inst, dict):
            continue
        bpath = str(inst.get("binaryPath") or "").lower()
        if WRAPPER_BASENAME in bpath:
            return inst
    return {}


def resolve_runtime_env(t3_settings: dict) -> dict[str, str]:
    merged: dict[str, str] = {}
    merged.update(parse_env_file(SERVICE_ENV_PATH))

    qwen_dir = Path(os.path.expanduser(os.environ.get("QWEN_CONFIG_DIR", str(Path.home() / ".qwen"))))
    merged.update(parse_env_file(qwen_dir / ".env"))

    explicit_id = os.environ.get("QWEN_T3_INSTANCE_ID", "").strip()
    inst = find_t3_instance(t3_settings, explicit_id)
    inst_env = inst.get("environment", []) if isinstance(inst, dict) else []
    if isinstance(inst_env, list):
        for item in inst_env:
            if not isinstance(item, dict):
                continue
            k = str(item.get("name") or "").strip()
            v = str(item.get("value") or "").strip()
            if k and v and not item.get("redacted"):
                merged[k] = v
    elif isinstance(inst_env, dict):
        for k, v in inst_env.items():
            if isinstance(v, dict) and not v.get("redacted") and str(v.get("value", "")).strip():
                merged[str(k)] = str(v["value"]).strip()
            elif isinstance(v, str) and v.strip():
                merged[str(k)] = v.strip()

    for k, v in os.environ.items():
        if v.strip():
            merged[k] = v.strip()

    return merged


def normalize_v1_base_url(base_url: str) -> str:
    url = base_url.strip().rstrip("/")
    if not url:
        return ""
    parsed = urllib.parse.urlparse(url)
    if parsed.path.rstrip("/") in ("", "/"):
        return f"{url}/v1"
    return url


def deep_merge_dicts(base: dict, override: dict) -> dict:
    result = copy.deepcopy(base)
    for k, v in override.items():
        if isinstance(v, dict) and isinstance(result.get(k), dict):
            result[k] = deep_merge_dicts(result[k], v)
        else:
            result[k] = copy.deepcopy(v)
    return result


def build_qwen_plan(env: dict[str, str]) -> tuple[dict[str, str], dict]:
    extra_env: dict[str, str] = {}

    openai_base = env_first(env, ("QWEN_BASE_URL", "QWEN_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL"))
    fireworks_key = env_first(env, ("FIREWORKS_API_KEY",))
    openai_key = env_first(env, ("QWEN_API_KEY", "QWEN_T3_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY"))
    model = env_first(env, ("QWEN_MODEL", "OPENAI_MODEL", "QWEN_T3_MODEL"))

    if openai_base or fireworks_key:
        resolved_base = normalize_v1_base_url(openai_base or "https://api.fireworks.ai/inference/v1")
        resolved_key = openai_key or fireworks_key
        extra_env["OPENAI_BASE_URL"] = resolved_base
        if resolved_key:
            extra_env["OPENAI_API_KEY"] = resolved_key
    elif openai_key:
        extra_env["OPENAI_API_KEY"] = openai_key

    if model:
        extra_env["OPENAI_MODEL"] = model
        extra_env["QWEN_MODEL"] = model

    patch: dict = {}
    if extra_env.get("OPENAI_BASE_URL") or extra_env.get("OPENAI_API_KEY"):
        patch["security"] = {"auth": {"selectedType": "openai"}}
        if model or extra_env.get("OPENAI_BASE_URL"):
            entry: dict = {
                "id": model or "default",
                "name": model or "Custom OpenAI Gateway",
                "envKey": "OPENAI_API_KEY",
            }
            if extra_env.get("OPENAI_BASE_URL"):
                entry["baseUrl"] = extra_env["OPENAI_BASE_URL"]
            patch["modelProviders"] = {"openai": [entry]}
            if model:
                patch["model"] = {"name": model}

    return extra_env, patch


def atomic_write_text(path: Path, content: str, mode: int = 0o600) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    fd, tmp_name = tempfile.mkstemp(dir=str(path.parent), prefix=f".{path.name}.", suffix=".tmp")
    tmp_path = Path(tmp_name)
    try:
        with os.fdopen(fd, "w", encoding="utf-8") as handle:
            handle.write(content)
        os.chmod(tmp_path, mode)
        os.replace(tmp_path, path)
    finally:
        if tmp_path.exists():
            try:
                tmp_path.unlink()
            except OSError:
                pass


def write_qwen_settings(settings_path: Path, patch: dict) -> bool:
    if not patch:
        return False
    existing = read_json_dict(settings_path)
    merged = deep_merge_dicts(existing, patch)
    rendered = json.dumps(merged, indent=2) + "\n"
    if settings_path.exists():
        try:
            if settings_path.read_text(encoding="utf-8") == rendered:
                return False
        except OSError:
            pass
    atomic_write_text(settings_path, rendered, mode=0o600)
    return True


def is_same_file(a: Path, b: Path) -> bool:
    try:
        return os.path.samefile(a, b)
    except OSError:
        return os.path.realpath(a) == os.path.realpath(b)


def find_real_binary() -> str:
    self_path = Path(__file__).resolve()
    override = os.environ.get("QWEN_REAL_BIN", "").strip()
    if override and os.path.isfile(override):
        return override

    candidates: list[Path] = []
    if os.name == "nt":
        appdata = os.environ.get("APPDATA", "")
        localappdata = os.environ.get("LOCALAPPDATA", "")
        candidates.extend([
            Path.home() / ".local" / "bin" / "qwen.exe",
            Path(localappdata) / "Programs" / "qwen" / "qwen.exe" if localappdata else Path(),
            Path(appdata) / "npm" / "qwen.cmd" if appdata else Path(),
        ])
        for name in ("qwen.exe", "qwen.cmd", "qwen"):
            found = shutil.which(name)
            if found:
                candidates.append(Path(found))
    else:
        candidates.extend([
            Path.home() / ".local" / "bin" / "qwen",
            Path.home() / ".npm-global" / "bin" / "qwen",
            Path("/opt/homebrew/bin/qwen"),
            Path("/usr/local/bin/qwen"),
            Path("/usr/bin/qwen"),
        ])
        for directory in os.environ.get("PATH", "").split(os.pathsep):
            if directory:
                candidates.append(Path(directory) / "qwen")

    for candidate in candidates:
        if not str(candidate) or not candidate.is_file():
            continue
        if os.name != "nt" and not os.access(candidate, os.X_OK):
            continue
        if is_same_file(candidate, self_path):
            continue
        if candidate.stem.lower().startswith(WRAPPER_BASENAME):
            continue
        return str(candidate)

    raise FileNotFoundError("Could not locate real qwen binary. Set QWEN_REAL_BIN to its full path.")


def main() -> int:
    args = sys.argv[1:]

    if args and args[0] in ("--sync-config", "--print-config"):
        mode = args[0]
        parser = argparse.ArgumentParser(prog=f"{WRAPPER_BASENAME} {mode}")
        parser.add_argument("--show-secrets", action="store_true")
        parsed = parser.parse_args(args[1:])

        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings)
        extra_env, patch = build_qwen_plan(env)
        qwen_dir = Path(os.path.expanduser(env_first(env, ("QWEN_CONFIG_DIR",)) or str(Path.home() / ".qwen")))
        settings_path = qwen_dir / "settings.json"

        if mode == "--sync-config":
            changed = write_qwen_settings(settings_path, patch)
            print(f"{'Synced' if changed else 'Unchanged'} Qwen settings at {settings_path}")
            return 0

        preview_env = extra_env if parsed.show_secrets else {
            k: ("***" if any(tok in k.lower() for tok in ("key", "token", "secret")) else v)
            for k, v in extra_env.items()
        }
        print(json.dumps({"settings_path": str(settings_path), "settings_patch": patch, "extra_env": preview_env}, indent=2))
        return 0

    is_utility = bool(args) and args[0] in UTILITY_COMMANDS
    if not is_utility:
        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings)
        extra_env, patch = build_qwen_plan(env)
        for k, v in extra_env.items():
            if v and not os.environ.get(k):
                os.environ[k] = v
        if patch and env_bool(env, ("QWEN_T3_WRITE_CONFIG",), False):
            qwen_dir = Path(os.path.expanduser(env_first(env, ("QWEN_CONFIG_DIR",)) or str(Path.home() / ".qwen")))
            try:
                write_qwen_settings(qwen_dir / "settings.json", patch)
            except Exception:
                pass

    real_bin = find_real_binary()
    if os.name == "nt":
        return subprocess.call([real_bin, *args])

    os.execv(real_bin, [real_bin, *args])
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
