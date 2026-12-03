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

WRAPPER_BASENAME = "openhands-t3-wrapper"
CANDIDATE_INSTANCE_IDS = ("acpRegistry_openhands", "openhands")
KNOWN_LITELLM_PREFIXES = (
    "openai/",
    "anthropic/",
    "litellm_proxy/",
    "deepseek/",
    "openrouter/",
    "fireworks_ai/",
    "gemini/",
    "vertex_ai/",
    "bedrock/",
    "azure/",
    "ollama/",
    "groq/",
    "xai/",
)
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

    explicit_id = os.environ.get("OPENHANDS_T3_INSTANCE_ID", "").strip()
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


def build_openhands_env(env: dict[str, str]) -> tuple[dict[str, str], bool]:
    extra_env: dict[str, str] = {}

    openai_base = env_first(env, ("LLM_BASE_URL", "OPENHANDS_BASE_URL", "OPENHANDS_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL"))
    anthropic_base = env_first(env, ("ANTHROPIC_BASE_URL",))

    fireworks_key = env_first(env, ("FIREWORKS_API_KEY",))
    llm_key = env_first(env, ("LLM_API_KEY", "OPENHANDS_API_KEY", "OPENHANDS_T3_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY"))
    anthropic_key = env_first(env, ("ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY"))
    model = env_first(env, ("LLM_MODEL", "OPENHANDS_MODEL", "OPENHANDS_T3_MODEL", "OPENAI_MODEL"))

    use_openai_compat = False
    if openai_base or (fireworks_key and not anthropic_base):
        resolved_base = normalize_v1_base_url(openai_base or "https://api.fireworks.ai/inference/v1")
        resolved_key = llm_key or fireworks_key or anthropic_key
        extra_env["LLM_BASE_URL"] = resolved_base
        if resolved_key:
            extra_env["LLM_API_KEY"] = resolved_key
        use_openai_compat = True
    elif anthropic_base:
        resolved_base = anthropic_base.strip().rstrip("/")
        resolved_key = llm_key or anthropic_key or fireworks_key
        extra_env["LLM_BASE_URL"] = resolved_base
        if resolved_key:
            extra_env["LLM_API_KEY"] = resolved_key
    else:
        resolved_key = llm_key or anthropic_key
        if resolved_key:
            extra_env["LLM_API_KEY"] = resolved_key

    if model:
        if use_openai_compat and not model.startswith(KNOWN_LITELLM_PREFIXES):
            extra_env["LLM_MODEL"] = f"openai/{model}"
        elif anthropic_base and not use_openai_compat and not model.startswith(KNOWN_LITELLM_PREFIXES):
            extra_env["LLM_MODEL"] = f"anthropic/{model}"
        else:
            extra_env["LLM_MODEL"] = model

    should_override_envs = bool(extra_env.get("LLM_BASE_URL") or extra_env.get("LLM_API_KEY") or extra_env.get("LLM_MODEL"))
    if should_override_envs and not env_bool(env, ("OPENHANDS_T3_OVERRIDE_ENVS",), True):
        should_override_envs = False

    return extra_env, should_override_envs


def is_same_file(a: Path, b: Path) -> bool:
    try:
        return os.path.samefile(a, b)
    except OSError:
        return os.path.realpath(a) == os.path.realpath(b)


def find_real_binary() -> str:
    self_path = Path(__file__).resolve()
    override = os.environ.get("OPENHANDS_REAL_BIN", "").strip()
    if override and os.path.isfile(override):
        return override

    candidates: list[Path] = []
    if os.name == "nt":
        localappdata = os.environ.get("LOCALAPPDATA", "")
        candidates.extend([
            Path.home() / ".local" / "bin" / "openhands.exe",
            Path(localappdata) / "Programs" / "openhands" / "openhands.exe" if localappdata else Path(),
        ])
        for name in ("openhands.exe", "openhands.cmd", "openhands"):
            found = shutil.which(name)
            if found:
                candidates.append(Path(found))
    else:
        candidates.extend([
            Path.home() / ".local" / "bin" / "openhands",
            Path("/opt/homebrew/bin/openhands"),
            Path("/usr/local/bin/openhands"),
            Path("/usr/bin/openhands"),
        ])
        for directory in os.environ.get("PATH", "").split(os.pathsep):
            if directory:
                candidates.append(Path(directory) / "openhands")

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

    raise FileNotFoundError("Could not locate real openhands binary. Set OPENHANDS_REAL_BIN to its full path.")


def main() -> int:
    args = sys.argv[1:]

    if args and args[0] in ("--print-config", "--sync-config"):
        mode = args[0]
        parser = argparse.ArgumentParser(prog=f"{WRAPPER_BASENAME} {mode}")
        parser.add_argument("--show-secrets", action="store_true")
        parsed = parser.parse_args(args[1:])

        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings)
        extra_env, should_override = build_openhands_env(env)
        preview = extra_env if parsed.show_secrets else {
            k: ("***" if any(tok in k.lower() for tok in ("key", "token", "secret")) else v)
            for k, v in extra_env.items()
        }
        print(json.dumps({
            "extra_env": preview,
            "inject_flags": ["--override-with-envs"] if should_override else [],
        }, indent=2))
        return 0

    is_utility = bool(args) and args[0] in UTILITY_COMMANDS
    final_args = list(args)
    if not is_utility:
        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings)
        extra_env, should_override = build_openhands_env(env)
        for k, v in extra_env.items():
            if v and not os.environ.get(k):
                os.environ[k] = v
        if should_override and "--override-with-envs" not in final_args:
            final_args = ["--override-with-envs", *final_args]

    real_bin = find_real_binary()
    if os.name == "nt":
        return subprocess.call([real_bin, *final_args])

    os.execv(real_bin, [real_bin, *final_args])
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
