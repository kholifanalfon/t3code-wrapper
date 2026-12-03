@echo off & setlocal & (where python >nul 2>nul && (python -x "%~f0" %* & exit /b %errorlevel%) || (py -3 -x "%~f0" %* & exit /b %errorlevel%))
#!/usr/bin/env python3
import argparse
import copy
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import urllib.parse
from pathlib import Path

T3CODE_HOME = Path(os.environ.get("T3CODE_HOME", Path.home() / ".t3"))
T3_SETTINGS_PATH = T3CODE_HOME / "userdata" / "settings.json"
SERVICE_ENV_PATH = T3CODE_HOME / "service.env"

DEFAULT_INSTANCE_ID = os.environ.get("OPENCODE_T3_INSTANCE_ID", "opencode").strip() or "opencode"
DEFAULT_DISCOVERY_TTL = int(os.environ.get("OPENCODE_T3_TTL", "86400"))

DISCOVERY_PLUGIN = "opencode-models-discovery@latest"
VARIANTS_PLUGIN = "github:kholifanalfon/opencode-newapi-variants"

UTILITY_COMMANDS = frozenset({"--version", "-v", "--help", "-h", "help", "upgrade", "update", "uninstall", "completion", "completions"})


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


def strip_jsonc(text: str) -> str:
    out: list[str] = []
    i = 0
    n = len(text)
    in_string = False
    escape = False
    while i < n:
        ch = text[i]
        if in_string:
            out.append(ch)
            if escape:
                escape = False
            elif ch == "\\":
                escape = True
            elif ch == '"':
                in_string = False
            i += 1
            continue
        if ch == '"':
            in_string = True
            out.append(ch)
            i += 1
            continue
        if ch == "/" and i + 1 < n and text[i + 1] == "/":
            i += 2
            while i < n and text[i] not in ("\r", "\n"):
                i += 1
            continue
        if ch == "/" and i + 1 < n and text[i + 1] == "*":
            i += 2
            while i + 1 < n and not (text[i] == "*" and text[i + 1] == "/"):
                i += 1
            i += 2
            continue
        out.append(ch)
        i += 1
    no_comments = "".join(out)
    # Remove trailing commas before } or ] outside strings
    cleaned: list[str] = []
    i = 0
    m = len(no_comments)
    in_string = False
    escape = False
    while i < m:
        ch = no_comments[i]
        if in_string:
            cleaned.append(ch)
            if escape:
                escape = False
            elif ch == "\\":
                escape = True
            elif ch == '"':
                in_string = False
            i += 1
            continue
        if ch == '"':
            in_string = True
            cleaned.append(ch)
            i += 1
            continue
        if ch == ",":
            j = i + 1
            while j < m and no_comments[j] in (" ", "\t", "\r", "\n"):
                j += 1
            if j < m and no_comments[j] in ("}", "]"):
                i += 1
                continue
        cleaned.append(ch)
        i += 1
    return "".join(cleaned)


def read_json_dict(path: Path, allow_jsonc: bool = False) -> dict:
    if not path.exists():
        return {}
    try:
        raw = path.read_text(encoding="utf-8")
        if allow_jsonc:
            raw = strip_jsonc(raw)
        data = json.loads(raw)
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


def resolve_opencode_config_dir(env: dict[str, str]) -> Path:
    explicit = env.get("OPENCODE_CONFIG_DIR", "").strip()
    if explicit:
        return Path(os.path.expanduser(explicit)).resolve()
    xdg = env.get("XDG_CONFIG_HOME", "").strip()
    if xdg:
        return (Path(os.path.expanduser(xdg)) / "opencode").resolve()
    return (Path.home() / ".config" / "opencode").resolve()


def resolve_runtime_env(t3_settings: dict, instance_id: str) -> dict[str, str]:
    merged: dict[str, str] = {}
    merged.update(parse_env_file(SERVICE_ENV_PATH))

    inst = t3_settings.get("providerInstances", {}).get(instance_id, {})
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


def normalize_openai_base_url(base_url: str) -> str:
    url = base_url.strip().rstrip("/")
    if not url:
        return ""
    parsed = urllib.parse.urlparse(url)
    path = parsed.path.rstrip("/")
    if path in ("", "/"):
        return f"{url}/v1"
    return url


def normalize_anthropic_base_url(base_url: str) -> str:
    return base_url.strip().rstrip("/")


def is_fireworks_url(url: str) -> bool:
    return "fireworks.ai" in url.lower()


def is_official_anthropic_url(url: str) -> bool:
    host = urllib.parse.urlparse(url).netloc.lower()
    return host == "api.anthropic.com" or host.endswith(".anthropic.com")


def is_official_openai_url(url: str) -> bool:
    host = urllib.parse.urlparse(url).netloc.lower()
    return host == "api.openai.com"


def deep_merge_dicts(base: dict, override: dict) -> dict:
    result = copy.deepcopy(base)
    for k, v in override.items():
        if isinstance(v, dict) and isinstance(result.get(k), dict):
            result[k] = deep_merge_dicts(result[k], v)
        else:
            result[k] = copy.deepcopy(v)
    return result


def merge_unique_strings(existing: object, required: list[str]) -> list[str]:
    merged: list[str] = []
    if isinstance(existing, list):
        for item in existing:
            if isinstance(item, str) and item.strip() and item not in merged:
                merged.append(item)
    for item in required:
        if item not in merged:
            merged.append(item)
    return merged


def plugin_base_name(spec: str) -> str:
    s = spec.strip()
    if s.startswith("github:"):
        return s.split("#", 1)[0]
    if s.startswith("@"):
        parts = s.split("@")
        return f"@{parts[1]}" if len(parts) >= 2 else s
    return s.split("@", 1)[0]


def ensure_plugins(existing: object, required: list[str]) -> list[str]:
    items = list(existing) if isinstance(existing, list) else []
    out: list[str] = []
    seen_bases: set[str] = set()
    for item in items:
        if isinstance(item, str) and item.strip():
            out.append(item)
            seen_bases.add(plugin_base_name(item))
    for req in required:
        base = plugin_base_name(req)
        if base not in seen_bases:
            out.append(req)
            seen_bases.add(base)
    return out


def build_config_patch(env: dict[str, str], existing_cfg: dict) -> tuple[dict, dict[str, str]]:
    """Return (opencode_config_patch, extra_env_exports)."""
    extra_env: dict[str, str] = {}
    patch: dict = {}

    provider_hint = env_first(env, ("OPENCODE_T3_PROVIDER",)).lower() or "auto"
    openai_base = env_first(env, ("OPENCODE_BASE_URL", "OPENCODE_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL"))
    anthropic_base = env_first(env, ("ANTHROPIC_BASE_URL",))

    fireworks_key = env_first(env, ("FIREWORKS_API_KEY",))
    openai_key = env_first(env, ("OPENCODE_API_KEY", "OPENCODE_T3_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY"))
    anthropic_key = env_first(env, ("ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY"))

    model_override = env_first(env, ("OPENCODE_MODEL", "OPENCODE_T3_MODEL"))

    use_fireworks = (
        provider_hint == "fireworks"
        or (openai_base and is_fireworks_url(openai_base))
        or (anthropic_base and is_fireworks_url(anthropic_base))
        or (bool(fireworks_key) and not openai_base and not anthropic_base and provider_hint == "auto")
    )

    if use_fireworks:
        fw_key = fireworks_key or openai_key or anthropic_key
        if fw_key and not env.get("FIREWORKS_API_KEY"):
            extra_env["FIREWORKS_API_KEY"] = fw_key

        # Native OpenCode fireworks-ai activates automatically via FIREWORKS_API_KEY.
        # Only inject custom provider block if user explicitly set a custom Fireworks base URL or provider id.
        raw_fw_base = openai_base or anthropic_base
        parsed_fw = urllib.parse.urlparse(raw_fw_base) if raw_fw_base else None
        is_standard_fw = (
            parsed_fw is not None
            and parsed_fw.netloc.lower() == "api.fireworks.ai"
            and parsed_fw.path.rstrip("/") in ("", "/inference", "/inference/v1")
        )
        custom_pid = env_first(env, ("OPENCODE_T3_PROVIDER_ID",))
        if raw_fw_base and not is_standard_fw:
            fw_base = normalize_openai_base_url(raw_fw_base)
            pid = custom_pid or "fireworks-ai"
            provider_cfg: dict = {
                "name": env_first(env, ("OPENCODE_T3_PROVIDER_NAME",)) or "Fireworks AI",
                "package": env_first(env, ("OPENCODE_T3_PACKAGE",)) or "@opencode/ai/providers/fireworks",
                "settings": {
                    "baseURL": fw_base,
                },
            }
            if fw_key:
                provider_cfg["settings"]["apiKey"] = fw_key
            patch["providers"] = {pid: provider_cfg}
            if model_override:
                patch["model"] = model_override if "/" in model_override else f"{pid}/{model_override}"
        elif model_override:
            pid = custom_pid or "fireworks-ai"
            patch["model"] = model_override if "/" in model_override else f"{pid}/{model_override}"

        return patch, extra_env

    # Custom Anthropic-compatible gateway (only when no OpenAI/OpenCode base URL is set)
    if anthropic_base and not openai_base and not is_official_anthropic_url(anthropic_base) and provider_hint in ("auto", "anthropic", "custom"):
        base_url = normalize_anthropic_base_url(anthropic_base)
        api_key = anthropic_key or openai_key
        pid = env_first(env, ("OPENCODE_T3_PROVIDER_ID",)) or "anthropic-custom"
        pname = env_first(env, ("OPENCODE_T3_PROVIDER_NAME",)) or "Anthropic Gateway"
        pkg = env_first(env, ("OPENCODE_T3_PACKAGE",)) or "@opencode/ai/providers/anthropic-compatible"

        settings_obj: dict = {"baseURL": base_url}
        if api_key:
            settings_obj["apiKey"] = api_key
        if env_bool(env, ("OPENCODE_T3_DISCOVERY",), False):
            settings_obj["modelsDiscovery"] = {
                "enabled": True,
                "smartModelName": False,
                "pruneMissing": True,
                "cache": {"enabled": True, "ttlSeconds": DEFAULT_DISCOVERY_TTL},
            }

        patch["providers"] = {
            pid: {
                "name": pname,
                "package": pkg,
                "settings": settings_obj,
            }
        }
        if model_override:
            patch["model"] = model_override if "/" in model_override else f"{pid}/{model_override}"
        return patch, extra_env

    # Official OpenAI key only (no custom base URL)
    if openai_base and is_official_openai_url(openai_base):
        if openai_key and not env.get("OPENAI_API_KEY"):
            extra_env["OPENAI_API_KEY"] = openai_key
        if model_override:
            patch["model"] = model_override if "/" in model_override else f"openai/{model_override}"
        return patch, extra_env

    # New API / OpenAI-compatible gateway
    if openai_base:
        base_url = normalize_openai_base_url(openai_base)
        api_key = openai_key or anthropic_key or fireworks_key
        pid = env_first(env, ("OPENCODE_T3_PROVIDER_ID",)) or "new-api"
        existing_provider = existing_cfg.get("providers", {}).get(pid, {})
        existing_name = existing_provider.get("name") if isinstance(existing_provider, dict) else ""
        pname = env_first(env, ("OPENCODE_T3_PROVIDER_NAME",)) or existing_name or "New API"
        pkg = env_first(env, ("OPENCODE_T3_PACKAGE",)) or "@opencode/ai/providers/openai-compatible"

        use_discovery = env_bool(env, ("OPENCODE_T3_DISCOVERY",), True)
        use_variants = env_bool(env, ("OPENCODE_T3_VARIANTS",), True) and pkg == "@opencode/ai/providers/openai-compatible"

        settings_obj: dict = {"baseURL": base_url}
        if api_key:
            settings_obj["apiKey"] = api_key
        if use_discovery:
            settings_obj["modelsDiscovery"] = {
                "enabled": True,
                "smartModelName": False,
                "pruneMissing": True,
                "cache": {"enabled": True, "ttlSeconds": DEFAULT_DISCOVERY_TTL},
            }

        provider_entry: dict = {
            "name": pname,
            "package": pkg,
            "settings": settings_obj,
        }

        if pkg in ("@opencode/ai/providers/openai-compatible", "@opencode/ai/providers/openai-compatible-responses"):
            reasoning_field = env_first(env, ("OPENCODE_T3_REASONING_FIELD",)) or "reasoning_content"
            require_reasoning = env_bool(env, ("OPENCODE_T3_REQUIRE_REASONING",), True)
            provider_entry["compatibility"] = {
                "reasoningField": reasoning_field,
                "requireReasoning": require_reasoning,
            }

        patch["providers"] = {pid: provider_entry}

        required_plugins: list[str] = []
        if use_discovery:
            required_plugins.append(DISCOVERY_PLUGIN)
        if use_variants:
            required_plugins.append(VARIANTS_PLUGIN)
        if required_plugins:
            patch["plugins"] = ensure_plugins(existing_cfg.get("plugins"), required_plugins)

        if model_override:
            patch["model"] = model_override if "/" in model_override else f"{pid}/{model_override}"

        return patch, extra_env

    # Fallback: export keys / default model if provided without custom URL
    if openai_key and not env.get("OPENAI_API_KEY"):
        extra_env["OPENAI_API_KEY"] = openai_key
    if anthropic_key and not env.get("ANTHROPIC_API_KEY"):
        extra_env["ANTHROPIC_API_KEY"] = anthropic_key
    if model_override:
        patch["model"] = model_override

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


def is_same_file(a: Path, b: Path) -> bool:
    try:
        return os.path.samefile(a, b)
    except OSError:
        return os.path.realpath(a) == os.path.realpath(b)


def find_real_opencode() -> str:
    self_path = Path(__file__).resolve()
    override = os.environ.get("OPENCODE_REAL_BIN", "").strip()
    if override and os.path.isfile(override):
        return override

    candidates: list[Path] = []
    if os.name == "nt":
        appdata = os.environ.get("APPDATA", "")
        localappdata = os.environ.get("LOCALAPPDATA", "")
        candidates.extend([
            Path.home() / ".opencode" / "bin" / "opencode.exe",
            Path.home() / ".local" / "bin" / "opencode.exe",
            Path(localappdata) / "Programs" / "opencode" / "opencode.exe" if localappdata else Path(),
            Path(appdata) / "npm" / "opencode.cmd" if appdata else Path(),
        ])
        for name in ("opencode.exe", "opencode.cmd", "opencode"):
            found = shutil.which(name)
            if found:
                candidates.append(Path(found))
    else:
        candidates.extend([
            Path.home() / ".opencode" / "bin" / "opencode",
            Path.home() / ".local" / "bin" / "opencode",
            Path("/opt/homebrew/bin/opencode"),
            Path("/usr/local/bin/opencode"),
            Path("/usr/bin/opencode"),
        ])
        for directory in os.environ.get("PATH", "").split(os.pathsep):
            if directory:
                candidates.append(Path(directory) / "opencode")

    for candidate in candidates:
        if not str(candidate) or not candidate.is_file():
            continue
        if os.name != "nt" and not os.access(candidate, os.X_OK):
            continue
        if is_same_file(candidate, self_path):
            continue
        if candidate.stem.lower().startswith("opencode-t3-wrapper"):
            continue
        return str(candidate)

    raise FileNotFoundError("Could not locate real opencode binary. Set OPENCODE_REAL_BIN to its full path.")


def write_opencode_config(config_path: Path, patch: dict) -> bool:
    if not patch:
        return True
    existing = read_json_dict(config_path, allow_jsonc=True)
    if "$schema" not in existing:
        existing["$schema"] = "https://opencode.ai/config.json"
    merged = deep_merge_dicts(existing, patch)
    if "plugins" in patch:
        merged["plugins"] = ensure_plugins(existing.get("plugins"), patch["plugins"])
    rendered = json.dumps(merged, indent=2) + "\n"
    if config_path.exists():
        try:
            if config_path.read_text(encoding="utf-8") == rendered:
                return True
        except OSError:
            pass
    atomic_write_text(config_path, rendered, mode=0o600)
    return True


def main() -> int:
    args = sys.argv[1:]

    if args and args[0] in ("--sync-config", "--print-config"):
        mode = args[0]
        parser = argparse.ArgumentParser(prog=f"opencode-t3-wrapper {mode}")
        parser.add_argument("--show-secrets", action="store_true")
        parsed = parser.parse_args(args[1:])

        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings, DEFAULT_INSTANCE_ID)
        config_dir = resolve_opencode_config_dir(env)
        config_path = config_dir / "opencode.json"
        existing_cfg = read_json_dict(config_path, allow_jsonc=True)
        patch, extra_env = build_config_patch(env, existing_cfg)

        if mode == "--sync-config":
            write_opencode_config(config_path, patch)
            print(f"Synced OpenCode config at {config_path}")
            return 0

        preview = {
            "config_path": str(config_path),
            "opencode_config_content": patch if parsed.show_secrets else redact_secrets(patch),
            "extra_env": extra_env if parsed.show_secrets else {k: "***" for k in extra_env},
        }
        print(json.dumps(preview, indent=2))
        return 0

    is_utility = bool(args) and args[0] in UTILITY_COMMANDS
    if not is_utility:
        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings, DEFAULT_INSTANCE_ID)
        config_dir = resolve_opencode_config_dir(env)
        config_path = config_dir / "opencode.json"
        existing_cfg = read_json_dict(config_path, allow_jsonc=True)
        patch, extra_env = build_config_patch(env, existing_cfg)

        for k, v in extra_env.items():
            if v and not os.environ.get(k):
                os.environ[k] = v

        if patch:
            if env_bool(env, ("OPENCODE_T3_WRITE_CONFIG",), False):
                try:
                    write_opencode_config(config_path, patch)
                except Exception:
                    pass
            else:
                existing_inline: dict = {}
                raw_inline = os.environ.get("OPENCODE_CONFIG_CONTENT", "").strip()
                if raw_inline:
                    try:
                        parsed_inline = json.loads(raw_inline)
                        if isinstance(parsed_inline, dict):
                            existing_inline = parsed_inline
                    except Exception:
                        existing_inline = {}
                merged_inline = deep_merge_dicts(patch, existing_inline)
                if "plugins" in patch or "plugins" in existing_inline:
                    merged_inline["plugins"] = ensure_plugins(
                        existing_inline.get("plugins") or patch.get("plugins"),
                        patch.get("plugins", []) if isinstance(patch.get("plugins"), list) else [],
                    )
                os.environ["OPENCODE_CONFIG_CONTENT"] = json.dumps(merged_inline, separators=(",", ":"))

    real_opencode = find_real_opencode()
    if os.name == "nt":
        return subprocess.call([real_opencode, *args])

    os.execv(real_opencode, [real_opencode, *args])
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
