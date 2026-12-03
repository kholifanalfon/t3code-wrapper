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

WRAPPER_BASENAME = "aider-t3-wrapper"
CANDIDATE_INSTANCE_IDS = ("acpRegistry_aider", "aider")
KNOWN_LITELLM_PREFIXES = (
    "openai/",
    "anthropic/",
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
    "mistral/",
)
UTILITY_COMMANDS = frozenset({
    "--version",
    "-v",
    "--help",
    "-h",
    "--list-models",
    "--models",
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

    explicit_id = os.environ.get("AIDER_T3_INSTANCE_ID", "").strip()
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


def prefix_model(model: str, prefix: str) -> str:
    m = model.strip()
    if not m:
        return ""
    if m.startswith(KNOWN_LITELLM_PREFIXES):
        return m
    return f"{prefix}{m}"


def build_aider_env(env: dict[str, str]) -> dict[str, str]:
    extra_env: dict[str, str] = {}

    openai_base = env_first(env, ("AIDER_OPENAI_API_BASE", "OPENAI_API_BASE", "AIDER_BASE_URL", "AIDER_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL"))
    anthropic_base = env_first(env, ("ANTHROPIC_API_BASE", "ANTHROPIC_BASE_URL"))

    fireworks_key = env_first(env, ("FIREWORKS_API_KEY",))
    openai_key = env_first(env, ("AIDER_OPENAI_API_KEY", "AIDER_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY"))
    anthropic_key = env_first(env, ("ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY"))

    model = env_first(env, ("AIDER_MODEL", "AIDER_T3_MODEL", "OPENAI_MODEL"))
    weak_model = env_first(env, ("AIDER_WEAK_MODEL",))
    editor_model = env_first(env, ("AIDER_EDITOR_MODEL",))

    model_prefix = ""
    if openai_base or (fireworks_key and not anthropic_base):
        resolved_base = normalize_v1_base_url(openai_base or "https://api.fireworks.ai/inference/v1")
        resolved_key = openai_key or fireworks_key or anthropic_key
        extra_env["OPENAI_API_BASE"] = resolved_base
        extra_env["AIDER_OPENAI_API_BASE"] = resolved_base
        if resolved_key:
            extra_env["OPENAI_API_KEY"] = resolved_key
            extra_env["AIDER_OPENAI_API_KEY"] = resolved_key
        model_prefix = "openai/"
    elif anthropic_base:
        resolved_base = anthropic_base.strip().rstrip("/")
        resolved_key = anthropic_key or openai_key or fireworks_key
        extra_env["ANTHROPIC_API_BASE"] = resolved_base
        if resolved_key:
            extra_env["ANTHROPIC_API_KEY"] = resolved_key
        model_prefix = "anthropic/"
    else:
        if openai_key:
            extra_env["OPENAI_API_KEY"] = openai_key
            extra_env["AIDER_OPENAI_API_KEY"] = openai_key
        if anthropic_key:
            extra_env["ANTHROPIC_API_KEY"] = anthropic_key

    for passthrough in ("DEEPSEEK_API_KEY", "OPENROUTER_API_KEY", "GEMINI_API_KEY", "FIREWORKS_API_KEY"):
        if env.get(passthrough) and not os.environ.get(passthrough):
            extra_env[passthrough] = env[passthrough]

    if model:
        extra_env["AIDER_MODEL"] = prefix_model(model, model_prefix) if model_prefix else model
    if weak_model:
        extra_env["AIDER_WEAK_MODEL"] = prefix_model(weak_model, model_prefix) if model_prefix else weak_model
    if editor_model:
        extra_env["AIDER_EDITOR_MODEL"] = prefix_model(editor_model, model_prefix) if model_prefix else editor_model

    return extra_env


def is_same_file(a: Path, b: Path) -> bool:
    try:
        return os.path.samefile(a, b)
    except OSError:
        return os.path.realpath(a) == os.path.realpath(b)


def find_real_binary() -> str:
    self_path = Path(__file__).resolve()
    override = os.environ.get("AIDER_REAL_BIN", "").strip()
    if override and os.path.isfile(override):
        return override

    candidates: list[Path] = []
    if os.name == "nt":
        localappdata = os.environ.get("LOCALAPPDATA", "")
        candidates.extend([
            Path.home() / ".local" / "bin" / "aider.exe",
            Path(localappdata) / "Programs" / "aider" / "aider.exe" if localappdata else Path(),
        ])
        for name in ("aider.exe", "aider.cmd", "aider"):
            found = shutil.which(name)
            if found:
                candidates.append(Path(found))
    else:
        candidates.extend([
            Path.home() / ".local" / "bin" / "aider",
            Path("/opt/homebrew/bin/aider"),
            Path("/usr/local/bin/aider"),
            Path("/usr/bin/aider"),
        ])
        for directory in os.environ.get("PATH", "").split(os.pathsep):
            if directory:
                candidates.append(Path(directory) / "aider")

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

    raise FileNotFoundError("Could not locate real aider binary. Set AIDER_REAL_BIN to its full path.")


def main() -> int:
    args = sys.argv[1:]

    if args and args[0] in ("--print-config", "--sync-config"):
        mode = args[0]
        parser = argparse.ArgumentParser(prog=f"{WRAPPER_BASENAME} {mode}")
        parser.add_argument("--show-secrets", action="store_true")
        parsed = parser.parse_args(args[1:])

        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings)
        extra_env = build_aider_env(env)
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
        extra_env = build_aider_env(env)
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
