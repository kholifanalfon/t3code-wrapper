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

WRAPPER_BASENAME = "muse-t3-wrapper"
CANDIDATE_INSTANCE_IDS = ("acpRegistry_muse", "muse-code", "muse")
UTILITY_COMMANDS = frozenset({
    "--version",
    "-v",
    "--help",
    "-h",
    "help",
    "auth",
    "login",
    "logout",
    "doctor",
    "update",
    "upgrade",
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

    explicit_id = os.environ.get("MUSE_T3_INSTANCE_ID", "").strip()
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


def resolve_muse_config_dir(env: dict[str, str]) -> Path:
    explicit = env_first(env, ("MUSE_CONFIG_DIR",))
    if explicit:
        return Path(os.path.expanduser(explicit)).resolve()
    xdg = env_first(env, ("XDG_CONFIG_HOME",))
    if xdg:
        return (Path(os.path.expanduser(xdg)) / "muse").resolve()
    return (Path.home() / ".config" / "muse").resolve()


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


def build_muse_plan(env: dict[str, str], existing_cfg: dict) -> tuple[dict, dict[str, str]]:
    raw_base = env_first(env, ("MUSE_BASE_URL", "MUSE_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL"))
    base_url = normalize_v1_base_url(raw_base) if raw_base else ""
    api_key = env_first(env, ("META_API_KEY", "MUSE_API_KEY", "MUSE_T3_API_KEY", "OPENAI_API_KEY", "FIREWORKS_API_KEY", "CODEX_API_KEY"))
    model = env_first(env, ("MUSE_MODEL", "MUSE_T3_MODEL", "OPENAI_MODEL"))
    provider = env_first(env, ("MUSE_PROVIDER", "MUSE_T3_PROVIDER"))

    extra_env: dict[str, str] = {}
    if api_key and not os.environ.get("META_API_KEY"):
        extra_env["META_API_KEY"] = api_key

    for passthrough_key in ("MUSE_AUTH_PATH", "MUSE_TRANSPORT_TRACE", "MUSE_SHELL_DROP_META_API_KEY", "XDG_CONFIG_HOME"):
        val = env.get(passthrough_key, "").strip()
        if val and not os.environ.get(passthrough_key):
            extra_env[passthrough_key] = val

    patch: dict = {}
    if base_url or model or provider:
        patch["schema_version"] = existing_cfg.get("schema_version") or 1
        if provider:
            patch["provider"] = provider
        elif "provider" not in existing_cfg:
            patch["provider"] = "meta"
        if model:
            patch["model"] = model
        if base_url:
            patch["endpoint_transport"] = {
                "base_url": base_url,
                "auth": env_first(env, ("MUSE_T3_AUTH_TYPE",)) or "bearer",
            }

    return patch, extra_env


def redact_secrets(obj: object) -> object:
    if isinstance(obj, dict):
        return {
            k: ("***" if any(tok in k.lower() for tok in ("key", "token", "secret")) else redact_secrets(v))
            for k, v in obj.items()
        }
    if isinstance(obj, list):
        return [redact_secrets(item) for item in obj]
    return obj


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


def write_muse_settings(settings_path: Path, patch: dict) -> bool:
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
    override = os.environ.get("MUSE_REAL_BIN", "").strip()
    if override and os.path.isfile(override):
        return override

    candidates: list[Path] = []
    if os.name == "nt":
        appdata = os.environ.get("APPDATA", "")
        localappdata = os.environ.get("LOCALAPPDATA", "")
        candidates.extend([
            Path.home() / ".muse" / "bin" / "muse.exe",
            Path.home() / ".local" / "bin" / "muse.exe",
            Path(localappdata) / "Programs" / "muse" / "muse.exe" if localappdata else Path(),
            Path(appdata) / "npm" / "muse.cmd" if appdata else Path(),
        ])
        for name in ("muse.exe", "muse.cmd", "muse"):
            found = shutil.which(name)
            if found:
                candidates.append(Path(found))
    else:
        candidates.extend([
            Path.home() / ".muse" / "bin" / "muse",
            Path.home() / ".local" / "bin" / "muse",
            Path("/opt/homebrew/bin/muse"),
            Path("/usr/local/bin/muse"),
            Path("/usr/bin/muse"),
        ])
        for directory in os.environ.get("PATH", "").split(os.pathsep):
            if directory:
                candidates.append(Path(directory) / "muse")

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

    raise FileNotFoundError("Could not locate real muse binary. Set MUSE_REAL_BIN to its full path.")


def main() -> int:
    args = sys.argv[1:]

    if args and args[0] in ("--sync-config", "--print-config"):
        mode = args[0]
        parser = argparse.ArgumentParser(prog=f"{WRAPPER_BASENAME} {mode}")
        parser.add_argument("--show-secrets", action="store_true")
        parsed = parser.parse_args(args[1:])

        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings)
        settings_path = resolve_muse_config_dir(env) / "settings.json"
        existing_cfg = read_json_dict(settings_path)
        patch, extra_env = build_muse_plan(env, existing_cfg)

        if mode == "--sync-config":
            changed = write_muse_settings(settings_path, patch)
            print(f"{'Updated' if changed else 'Unchanged'} Muse settings at {settings_path}")
            return 0

        preview = {
            "settings_path": str(settings_path),
            "settings_patch": patch if parsed.show_secrets else redact_secrets(patch),
            "extra_env": extra_env if parsed.show_secrets else {k: "***" for k in extra_env},
        }
        print(json.dumps(preview, indent=2))
        return 0

    is_utility = bool(args) and args[0] in UTILITY_COMMANDS
    if not is_utility:
        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings)
        settings_path = resolve_muse_config_dir(env) / "settings.json"
        existing_cfg = read_json_dict(settings_path)
        patch, extra_env = build_muse_plan(env, existing_cfg)

        for k, v in extra_env.items():
            if v and not os.environ.get(k):
                os.environ[k] = v

        if patch and env_bool(env, ("MUSE_T3_WRITE_CONFIG",), True):
            try:
                write_muse_settings(settings_path, patch)
            except Exception:
                pass

    real_bin = find_real_binary()
    if os.name == "nt":
        return subprocess.call([real_bin, *args])

    os.execv(real_bin, [real_bin, *args])
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
