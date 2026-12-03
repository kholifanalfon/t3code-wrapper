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

WRAPPER_BASENAME = "cline-t3-wrapper"
CANDIDATE_INSTANCE_IDS = ("acpRegistry_cline", "cline")
UTILITY_COMMANDS = frozenset({
    "--version",
    "-v",
    "--help",
    "-h",
    "help",
    "version",
    "auth",
    "config",
    "doctor",
    "update",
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

    explicit_id = os.environ.get("CLINE_T3_INSTANCE_ID", "").strip()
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


def build_cline_env(env: dict[str, str]) -> tuple[dict[str, str], dict[str, str]]:
    extra_env: dict[str, str] = {}

    for passthrough_key in (
        "CLINE_DIR",
        "CLINE_DATA_DIR",
        "CLINE_MCP_SETTINGS_PATH",
        "CLINE_SANDBOX",
        "DEEPSEEK_API_KEY",
        "OPENROUTER_API_KEY",
        "GEMINI_API_KEY",
        "AI_GATEWAY_API_KEY",
        "V0_API_KEY",
    ):
        if env.get(passthrough_key) and not os.environ.get(passthrough_key):
            extra_env[passthrough_key] = env[passthrough_key]

    provider_hint = env_first(env, ("CLINE_PROVIDER", "CLINE_T3_PROVIDER")).lower()
    openai_base = env_first(env, ("CLINE_BASE_URL", "CLINE_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL"))
    anthropic_base = env_first(env, ("ANTHROPIC_BASE_URL",))

    cline_key = env_first(env, ("CLINE_API_KEY",))
    fireworks_key = env_first(env, ("FIREWORKS_API_KEY",))
    openai_key = env_first(env, ("OPENAI_API_KEY", "CODEX_API_KEY"))
    anthropic_key = env_first(env, ("ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY"))
    deepseek_key = env_first(env, ("DEEPSEEK_API_KEY",))
    openrouter_key = env_first(env, ("OPENROUTER_API_KEY",))
    model = env_first(env, ("CLINE_MODEL", "CLINE_T3_MODEL", "OPENAI_MODEL"))

    auth_summary: dict[str, str] = {}

    if openai_base or (fireworks_key and not anthropic_base):
        resolved_base = normalize_v1_base_url(openai_base or "https://api.fireworks.ai/inference/v1")
        resolved_key = cline_key or fireworks_key or openai_key or anthropic_key
        resolved_provider = provider_hint or "openai"
        extra_env["OPENAI_BASE_URL"] = resolved_base
        extra_env["CLINE_PROVIDER"] = resolved_provider
        if resolved_key:
            extra_env["OPENAI_API_KEY"] = resolved_key
            extra_env["CLINE_API_KEY"] = resolved_key
        auth_summary = {"provider": resolved_provider, "base_url": resolved_base, "api_key": resolved_key}
    elif anthropic_base:
        resolved_base = anthropic_base.strip().rstrip("/")
        resolved_key = cline_key or anthropic_key or fireworks_key or openai_key
        resolved_provider = provider_hint or "anthropic"
        extra_env["ANTHROPIC_BASE_URL"] = resolved_base
        extra_env["CLINE_PROVIDER"] = resolved_provider
        if resolved_key:
            extra_env["ANTHROPIC_API_KEY"] = resolved_key
            extra_env["CLINE_API_KEY"] = resolved_key
        auth_summary = {"provider": resolved_provider, "base_url": resolved_base, "api_key": resolved_key}
    else:
        resolved_provider = provider_hint
        if not resolved_provider:
            if openrouter_key:
                resolved_provider = "openrouter"
            elif deepseek_key:
                resolved_provider = "deepseek"
            elif anthropic_key:
                resolved_provider = "anthropic"
            elif openai_key:
                resolved_provider = "openai"
        resolved_key = cline_key or openai_key or anthropic_key or deepseek_key or openrouter_key
        if resolved_provider:
            extra_env["CLINE_PROVIDER"] = resolved_provider
        if resolved_key:
            extra_env["CLINE_API_KEY"] = resolved_key
        auth_summary = {"provider": resolved_provider, "base_url": "", "api_key": resolved_key}

    if model:
        extra_env["CLINE_MODEL"] = model
        auth_summary["model"] = model

    return extra_env, auth_summary


def is_same_file(a: Path, b: Path) -> bool:
    try:
        return os.path.samefile(a, b)
    except OSError:
        return os.path.realpath(a) == os.path.realpath(b)


def find_real_binary() -> str:
    self_path = Path(__file__).resolve()
    override = os.environ.get("CLINE_REAL_BIN", "").strip()
    if override and os.path.isfile(override):
        return override

    candidates: list[Path] = []
    if os.name == "nt":
        appdata = os.environ.get("APPDATA", "")
        localappdata = os.environ.get("LOCALAPPDATA", "")
        candidates.extend([
            Path.home() / ".cline" / "bin" / "cline.exe",
            Path.home() / ".local" / "bin" / "cline.exe",
            Path(localappdata) / "Programs" / "cline" / "cline.exe" if localappdata else Path(),
            Path(appdata) / "npm" / "cline.cmd" if appdata else Path(),
        ])
        for name in ("cline.exe", "cline.cmd", "cline"):
            found = shutil.which(name)
            if found:
                candidates.append(Path(found))
    else:
        candidates.extend([
            Path.home() / ".cline" / "bin" / "cline",
            Path.home() / ".local" / "bin" / "cline",
            Path.home() / ".npm-global" / "bin" / "cline",
            Path("/opt/homebrew/bin/cline"),
            Path("/usr/local/bin/cline"),
            Path("/usr/bin/cline"),
        ])
        for directory in os.environ.get("PATH", "").split(os.pathsep):
            if directory:
                candidates.append(Path(directory) / "cline")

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

    raise FileNotFoundError("Could not locate real cline binary. Set CLINE_REAL_BIN to its full path.")


def main() -> int:
    args = sys.argv[1:]

    if args and args[0] in ("--sync-config", "--print-config"):
        mode = args[0]
        parser = argparse.ArgumentParser(prog=f"{WRAPPER_BASENAME} {mode}")
        parser.add_argument("--show-secrets", action="store_true")
        parsed = parser.parse_args(args[1:])

        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings)
        extra_env, auth_summary = build_cline_env(env)

        if mode == "--sync-config":
            real_bin = find_real_binary()
            cmd = [real_bin, "auth"]
            if auth_summary.get("provider"):
                cmd.extend(["-p", auth_summary["provider"]])
            if auth_summary.get("api_key"):
                cmd.extend(["-k", auth_summary["api_key"]])
            if auth_summary.get("model"):
                cmd.extend(["-m", auth_summary["model"]])
            if auth_summary.get("base_url"):
                cmd.extend(["-b", auth_summary["base_url"]])
            return subprocess.call(cmd, env={**os.environ, **extra_env})

        preview_env = extra_env if parsed.show_secrets else {
            k: ("***" if any(tok in k.lower() for tok in ("key", "token", "secret")) else v)
            for k, v in extra_env.items()
        }
        preview_auth = auth_summary if parsed.show_secrets else {
            k: ("***" if k == "api_key" and v else v)
            for k, v in auth_summary.items()
        }
        print(json.dumps({"auth_summary": preview_auth, "extra_env": preview_env}, indent=2))
        return 0

    is_utility = bool(args) and args[0] in UTILITY_COMMANDS
    if not is_utility:
        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings)
        extra_env, _ = build_cline_env(env)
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
