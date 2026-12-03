@echo off & setlocal & (where python >nul 2>nul && (python -x "%~f0" %* & exit /b %errorlevel%) || (py -3 -x "%~f0" %* & exit /b %errorlevel%))
#!/usr/bin/env python3
import argparse
import json
import os
import shutil
import subprocess
import sys
import urllib.parse
from pathlib import Path

T3CODE_HOME = Path(os.environ.get("T3CODE_HOME", Path.home() / ".t3"))
T3_SETTINGS_PATH = T3CODE_HOME / "userdata" / "settings.json"
SERVICE_ENV_PATH = T3CODE_HOME / "service.env"

WRAPPER_BASENAME = "goose-t3-wrapper"
CANDIDATE_INSTANCE_IDS = ("acpRegistry_goose", "goose")
UTILITY_COMMANDS = frozenset({
    "--version",
    "-V",
    "-v",
    "--help",
    "-h",
    "help",
    "info",
    "configure",
    "update",
})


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

    explicit_id = os.environ.get("GOOSE_T3_INSTANCE_ID", "").strip()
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


def split_openai_host_and_path(base_url: str) -> tuple[str, str]:
    url = base_url.strip().rstrip("/")
    if not url:
        return "", ""
    parsed = urllib.parse.urlparse(url)
    host = f"{parsed.scheme}://{parsed.netloc}" if parsed.scheme and parsed.netloc else url
    path = parsed.path.strip("/")
    if not path:
        return host, "v1/chat/completions"
    if path.endswith("chat/completions"):
        return host, path
    if path.endswith("v1"):
        return host, f"{path}/chat/completions"
    return host, f"{path}/v1/chat/completions"


def build_goose_env(env: dict[str, str]) -> dict[str, str]:
    extra_env: dict[str, str] = {}

    for passthrough in (
        "GOOSE_TEMPERATURE",
        "GOOSE_MAX_TOKENS",
        "GOOSE_CONTEXT_LIMIT",
        "GOOSE_PROVIDER__TYPE",
        "GOOSE_PROVIDER__HOST",
        "GOOSE_PROVIDER__API_KEY",
        "OPENAI_HOST",
        "OPENAI_BASE_PATH",
        "ANTHROPIC_HOST",
    ):
        if env.get(passthrough) and not os.environ.get(passthrough):
            extra_env[passthrough] = env[passthrough]

    provider = env_first(env, ("GOOSE_PROVIDER", "GOOSE_T3_PROVIDER"))
    model = env_first(env, ("GOOSE_MODEL", "GOOSE_T3_MODEL", "OPENAI_MODEL"))
    openai_base = env_first(env, ("GOOSE_BASE_URL", "GOOSE_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL"))
    anthropic_base = env_first(env, ("ANTHROPIC_BASE_URL",))

    fireworks_key = env_first(env, ("FIREWORKS_API_KEY",))
    openai_key = env_first(env, ("GOOSE_API_KEY", "GOOSE_T3_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY"))
    anthropic_key = env_first(env, ("ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY"))

    if openai_base or (fireworks_key and not anthropic_base):
        resolved_base = openai_base or "https://api.fireworks.ai/inference/v1"
        host, base_path = split_openai_host_and_path(resolved_base)
        key = openai_key or fireworks_key or anthropic_key
        if not provider:
            provider = "openai"
        if host and not env.get("OPENAI_HOST"):
            extra_env["OPENAI_HOST"] = host
        if base_path and not env.get("OPENAI_BASE_PATH"):
            extra_env["OPENAI_BASE_PATH"] = base_path
        if key:
            extra_env["OPENAI_API_KEY"] = key
    elif anthropic_base:
        parsed = urllib.parse.urlparse(anthropic_base.strip().rstrip("/"))
        host = f"{parsed.scheme}://{parsed.netloc}" if parsed.scheme and parsed.netloc else anthropic_base.strip().rstrip("/")
        key = anthropic_key or openai_key or fireworks_key
        if not provider:
            provider = "anthropic"
        if host and not env.get("ANTHROPIC_HOST"):
            extra_env["ANTHROPIC_HOST"] = host
        if key:
            extra_env["ANTHROPIC_API_KEY"] = key
    else:
        if openai_key and not os.environ.get("OPENAI_API_KEY"):
            extra_env["OPENAI_API_KEY"] = openai_key
        if anthropic_key and not os.environ.get("ANTHROPIC_API_KEY"):
            extra_env["ANTHROPIC_API_KEY"] = anthropic_key

    if provider:
        extra_env["GOOSE_PROVIDER"] = provider
    if model:
        extra_env["GOOSE_MODEL"] = model

    return extra_env


def is_same_file(a: Path, b: Path) -> bool:
    try:
        return os.path.samefile(a, b)
    except OSError:
        return os.path.realpath(a) == os.path.realpath(b)


def find_real_binary() -> str:
    self_path = Path(__file__).resolve()
    override = os.environ.get("GOOSE_REAL_BIN", "").strip()
    if override and os.path.isfile(override):
        return override

    candidates: list[Path] = []
    if os.name == "nt":
        appdata = os.environ.get("APPDATA", "")
        localappdata = os.environ.get("LOCALAPPDATA", "")
        candidates.extend([
            Path.home() / ".local" / "bin" / "goose.exe",
            Path(localappdata) / "Programs" / "goose" / "goose.exe" if localappdata else Path(),
            Path(appdata) / "npm" / "goose.cmd" if appdata else Path(),
        ])
        for name in ("goose.exe", "goose.cmd", "goose"):
            found = shutil.which(name)
            if found:
                candidates.append(Path(found))
    else:
        candidates.extend([
            Path.home() / ".local" / "bin" / "goose",
            Path("/opt/homebrew/bin/goose"),
            Path("/usr/local/bin/goose"),
            Path("/usr/bin/goose"),
        ])
        for directory in os.environ.get("PATH", "").split(os.pathsep):
            if directory:
                candidates.append(Path(directory) / "goose")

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

    raise FileNotFoundError("Could not locate real goose binary. Set GOOSE_REAL_BIN to its full path.")


def main() -> int:
    args = sys.argv[1:]

    if args and args[0] in ("--print-config", "--sync-config"):
        mode = args[0]
        parser = argparse.ArgumentParser(prog=f"{WRAPPER_BASENAME} {mode}")
        parser.add_argument("--show-secrets", action="store_true")
        parsed = parser.parse_args(args[1:])

        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings)
        extra_env = build_goose_env(env)
        preview = extra_env if parsed.show_secrets else {
            k: ("***" if any(tok in k.lower() for tok in ("key", "token", "secret")) else v)
            for k, v in extra_env.items()
        }
        print(json.dumps({"extra_env": preview}, indent=2))
        return 0

    is_utility = bool(args) and args[0] in UTILITY_COMMANDS
    if not is_utility:
        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings)
        extra_env = build_goose_env(env)
        for k, v in extra_env.items():
            if v and not os.environ.get(k):
                os.environ[k] = v

    real_bin = find_real_binary()
    if os.name == "nt":
        return subprocess.call([real_bin, *args])

    os.execv(real_bin, [real_bin, *args])
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
