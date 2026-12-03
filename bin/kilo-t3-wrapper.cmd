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
import time
import urllib.parse
import urllib.request
from pathlib import Path

T3CODE_HOME = Path(os.environ.get("T3CODE_HOME", Path.home() / ".t3"))
T3_SETTINGS_PATH = T3CODE_HOME / "userdata" / "settings.json"
SERVICE_ENV_PATH = T3CODE_HOME / "service.env"

WRAPPER_BASENAME = "kilo-t3-wrapper"
CANDIDATE_INSTANCE_IDS = ("acpRegistry_kilo", "acpRegistry_kilocode", "kilo", "kilocode")
DEFAULT_TTL_SECONDS = int(os.environ.get("KILO_T3_TTL", "300"))
HTTP_TIMEOUT_SECONDS = float(os.environ.get("KILO_T3_TIMEOUT", "3.0"))
EFFORT_SUFFIXES = ("none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra")
UTILITY_COMMANDS = frozenset({
    "--version",
    "-v",
    "--help",
    "-h",
    "help",
    "upgrade",
    "update",
    "uninstall",
    "completion",
    "completions",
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

    explicit_id = os.environ.get("KILO_T3_INSTANCE_ID", "").strip()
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


def resolve_kilo_config_dir(env: dict[str, str]) -> Path:
    explicit = env_first(env, ("KILO_CONFIG_DIR",))
    if explicit:
        return Path(os.path.expanduser(explicit)).resolve()
    xdg = env_first(env, ("XDG_CONFIG_HOME",))
    if xdg:
        return (Path(os.path.expanduser(xdg)) / "kilo").resolve()
    return (Path.home() / ".config" / "kilo").resolve()


def normalize_v1_base_url(base_url: str) -> str:
    url = base_url.strip().rstrip("/")
    if not url:
        return ""
    parsed = urllib.parse.urlparse(url)
    if parsed.path.rstrip("/") in ("", "/"):
        return f"{url}/v1"
    return url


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


def split_model_effort_suffix(model_id: str) -> tuple[str, str | None]:
    lower = model_id.lower()
    for suffix in EFFORT_SUFFIXES:
        token = f"-{suffix}"
        if lower.endswith(token) and len(model_id) > len(token):
            return model_id[: -len(token)], suffix
    return model_id, None


def http_get_json(url: str, headers: dict[str, str]) -> dict | list:
    req = urllib.request.Request(url, headers=headers, method="GET")
    with urllib.request.urlopen(req, timeout=HTTP_TIMEOUT_SECONDS) as resp:
        raw = resp.read().decode("utf-8", errors="replace")
    return json.loads(raw)


def fetch_models(base_url: str, api_key: str, is_anthropic: bool, env: dict[str, str]) -> list[str]:
    if not base_url or not env_bool(env, ("KILO_T3_DISCOVERY",), True):
        return []
    custom = env_first(env, ("KILO_T3_MODELS",))
    if custom:
        return [m.strip() for m in custom.split(",") if m.strip()]

    headers = {"Accept": "application/json", "User-Agent": "kilo-t3-wrapper/1.0"}
    if is_anthropic:
        if api_key:
            headers["x-api-key"] = api_key
            headers["Authorization"] = f"Bearer {api_key}"
        headers["anthropic-version"] = "2023-06-01"
    elif api_key:
        headers["Authorization"] = f"Bearer {api_key}"

    ids: list[str] = []
    try:
        if is_fireworks_url(base_url):
            account = env_first(env, ("FIREWORKS_ACCOUNT", "KILO_T3_FIREWORKS_ACCOUNT")) or "fireworks"
            page_token = ""
            while True:
                q = urllib.parse.urlencode({"pageSize": 200, **({"pageToken": page_token} if page_token else {})})
                url = f"https://api.fireworks.ai/v1/accounts/{urllib.parse.quote(account)}/models?{q}"
                payload = http_get_json(url, headers)
                items = payload.get("models", []) if isinstance(payload, dict) else []
                for item in items if isinstance(items, list) else []:
                    if not isinstance(item, dict) or item.get("supportsChat") is False:
                        continue
                    name = str(item.get("name") or item.get("id") or "").strip()
                    if name:
                        ids.append(name)
                page_token = str(payload.get("nextPageToken") or "").strip() if isinstance(payload, dict) else ""
                if not page_token:
                    break
            if not ids:
                payload = http_get_json("https://api.fireworks.ai/inference/v1/models", headers)
                for item in (payload.get("data", []) if isinstance(payload, dict) else []):
                    mid = item.get("id") if isinstance(item, dict) else None
                    if isinstance(mid, str) and mid.strip():
                        ids.append(mid.strip())
        else:
            clean = base_url.rstrip("/")
            target = f"{clean}/models" if clean.endswith("/v1") else f"{clean}/v1/models"
            payload = http_get_json(target, headers)
            data = payload.get("data", []) if isinstance(payload, dict) else payload
            for item in data if isinstance(data, list) else []:
                mid = item.get("id") if isinstance(item, dict) else item
                if isinstance(mid, str) and mid.strip():
                    ids.append(mid.strip())
    except Exception:
        return []

    seen: set[str] = set()
    unique: list[str] = []
    for mid in ids:
        if env_bool(env, ("KILO_T3_FILTER_MAIN_MODELS",), True):
            base, suffix = split_model_effort_suffix(mid)
            if suffix and base in ids:
                mid = base
        if mid not in seen:
            seen.add(mid)
            unique.append(mid)
    return unique


def build_kilo_patch(env: dict[str, str], config_dir: Path, force_sync: bool = False) -> tuple[dict, dict[str, str]]:
    extra_env: dict[str, str] = {}
    patch: dict = {}

    for passthrough_key in ("KILO_PROVIDER", "KILO_API_KEY", "KILOCODE_MODEL", "KILO_ORG_ID", "KILO_CONFIG", "KILO_CONFIG_DIR", "KILO_AUTH_CONTENT"):
        if env.get(passthrough_key) and not os.environ.get(passthrough_key):
            extra_env[passthrough_key] = env[passthrough_key]

    provider_hint = env_first(env, ("KILO_T3_PROVIDER",)).lower() or "auto"
    openai_base = env_first(env, ("KILO_BASE_URL", "KILO_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL"))
    anthropic_base = env_first(env, ("ANTHROPIC_BASE_URL",))
    fireworks_key = env_first(env, ("FIREWORKS_API_KEY",))
    openai_key = env_first(env, ("KILO_API_KEY", "KILO_T3_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY"))
    anthropic_key = env_first(env, ("ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY"))
    model_override = env_first(env, ("KILOCODE_MODEL", "KILO_MODEL", "KILO_T3_MODEL"))

    use_fireworks = (
        provider_hint == "fireworks"
        or (openai_base and is_fireworks_url(openai_base))
        or (anthropic_base and is_fireworks_url(anthropic_base))
        or (bool(fireworks_key) and not openai_base and not anthropic_base and provider_hint == "auto")
    )

    if use_fireworks:
        fw_key = fireworks_key or openai_key or anthropic_key
        if fw_key and not os.environ.get("FIREWORKS_API_KEY"):
            extra_env["FIREWORKS_API_KEY"] = fw_key
        base_url = normalize_v1_base_url(openai_base or anthropic_base or "https://api.fireworks.ai/inference/v1")
        pid = env_first(env, ("KILO_T3_PROVIDER_ID",)) or "fireworks"
        pname = env_first(env, ("KILO_T3_PROVIDER_NAME",)) or "Fireworks AI"
        npm_pkg = env_first(env, ("KILO_T3_PACKAGE",)) or "@ai-sdk/openai-compatible"
        is_anth = False
        api_key = fw_key
    elif anthropic_base and not openai_base and not is_official_anthropic_url(anthropic_base):
        pid = env_first(env, ("KILO_T3_PROVIDER_ID",)) or "anthropic-custom"
        pname = env_first(env, ("KILO_T3_PROVIDER_NAME",)) or "Anthropic Gateway"
        npm_pkg = env_first(env, ("KILO_T3_PACKAGE",)) or "@ai-sdk/anthropic"
        base_url = anthropic_base.strip().rstrip("/")
        api_key = anthropic_key or openai_key
        is_anth = True
    elif openai_base and not is_official_openai_url(openai_base):
        pid = env_first(env, ("KILO_T3_PROVIDER_ID",)) or "new-api"
        pname = env_first(env, ("KILO_T3_PROVIDER_NAME",)) or "New API"
        npm_pkg = env_first(env, ("KILO_T3_PACKAGE",)) or "@ai-sdk/openai-compatible"
        base_url = normalize_v1_base_url(openai_base)
        api_key = openai_key or anthropic_key or fireworks_key
        is_anth = False
    else:
        if openai_key and not os.environ.get("OPENAI_API_KEY"):
            extra_env["OPENAI_API_KEY"] = openai_key
        if anthropic_key and not os.environ.get("ANTHROPIC_API_KEY"):
            extra_env["ANTHROPIC_API_KEY"] = anthropic_key
        if model_override:
            patch["model"] = model_override
        return patch, extra_env

    if api_key:
        extra_env["KILO_T3_RESOLVED_API_KEY"] = api_key

    cache_path = config_dir / ".t3_models_cache.json"
    cache = read_json_dict(cache_path)
    now = time.time()
    cache_fresh = (
        not force_sync
        and cache.get("provider_id") == pid
        and cache.get("base_url") == base_url
        and isinstance(cache.get("models"), list)
        and (now - float(cache.get("synced_at") or 0)) < max(0, DEFAULT_TTL_SECONDS)
    )

    model_ids: list[str] = []
    if cache_fresh:
        model_ids = [str(m) for m in cache["models"] if str(m).strip()]
    else:
        model_ids = fetch_models(base_url, api_key, is_anth, env)
        if not model_ids and isinstance(cache.get("models"), list) and cache.get("base_url") == base_url:
            model_ids = [str(m) for m in cache["models"] if str(m).strip()]

    target_model = model_override
    if target_model and "/" in target_model and target_model.split("/", 1)[0] == pid:
        target_model = target_model.split("/", 1)[1]
    if target_model and target_model not in model_ids:
        model_ids.insert(0, target_model)

    if not cache_fresh and model_ids:
        try:
            atomic_write_text(
                cache_path,
                json.dumps({"provider_id": pid, "base_url": base_url, "synced_at": now, "models": model_ids}, indent=2) + "\n",
            )
        except Exception:
            pass

    options_obj: dict = {"baseURL": base_url}
    if api_key:
        options_obj["apiKey"] = "{env:KILO_T3_RESOLVED_API_KEY}"

    models_map = {mid: {"name": mid} for mid in model_ids}
    patch["provider"] = {
        pid: {
            "npm": npm_pkg,
            "name": pname,
            "options": options_obj,
            **({"models": models_map} if models_map else {}),
        }
    }
    if model_override:
        patch["model"] = model_override if "/" in model_override else f"{pid}/{model_override}"

    return patch, extra_env


def redact_secrets(obj: object) -> object:
    if isinstance(obj, dict):
        return {
            k: ("***" if any(tok in k.lower() for tok in ("key", "token", "secret")) and not str(v).startswith("{env:") else redact_secrets(v))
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


def write_kilo_config(config_path: Path, patch: dict) -> bool:
    if not patch:
        return False
    existing = read_json_dict(config_path, allow_jsonc=True)
    merged = deep_merge_dicts(existing, patch)
    rendered = json.dumps(merged, indent=2) + "\n"
    if config_path.exists():
        try:
            if config_path.read_text(encoding="utf-8") == rendered:
                return False
        except OSError:
            pass
    atomic_write_text(config_path, rendered, mode=0o600)
    return True


def is_same_file(a: Path, b: Path) -> bool:
    try:
        return os.path.samefile(a, b)
    except OSError:
        return os.path.realpath(a) == os.path.realpath(b)


def find_real_binary() -> str:
    self_path = Path(__file__).resolve()
    override = env_first(os.environ, ("KILO_REAL_BIN", "KILOCODE_REAL_BIN"))
    if override and os.path.isfile(override):
        return override

    candidates: list[Path] = []
    if os.name == "nt":
        appdata = os.environ.get("APPDATA", "")
        localappdata = os.environ.get("LOCALAPPDATA", "")
        for name in ("kilo", "kilocode"):
            candidates.extend([
                Path.home() / ".kilo" / "bin" / f"{name}.exe",
                Path.home() / ".local" / "bin" / f"{name}.exe",
                Path(localappdata) / "Programs" / name / f"{name}.exe" if localappdata else Path(),
                Path(appdata) / "npm" / f"{name}.cmd" if appdata else Path(),
            ])
        for name in ("kilo.exe", "kilo.cmd", "kilo", "kilocode.exe", "kilocode.cmd", "kilocode"):
            found = shutil.which(name)
            if found:
                candidates.append(Path(found))
    else:
        for name in ("kilo", "kilocode"):
            candidates.extend([
                Path.home() / ".kilo" / "bin" / name,
                Path.home() / ".local" / "bin" / name,
                Path.home() / ".npm-global" / "bin" / name,
                Path(f"/opt/homebrew/bin/{name}"),
                Path(f"/usr/local/bin/{name}"),
                Path(f"/usr/bin/{name}"),
            ])
            for directory in os.environ.get("PATH", "").split(os.pathsep):
                if directory:
                    candidates.append(Path(directory) / name)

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

    raise FileNotFoundError("Could not locate real kilo/kilocode binary. Set KILO_REAL_BIN to its full path.")


def main() -> int:
    args = sys.argv[1:]

    if args and args[0] in ("--sync-config", "--print-config"):
        mode = args[0]
        parser = argparse.ArgumentParser(prog=f"{WRAPPER_BASENAME} {mode}")
        parser.add_argument("--force", action="store_true")
        parser.add_argument("--show-secrets", action="store_true")
        parsed = parser.parse_args(args[1:])

        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings)
        config_dir = resolve_kilo_config_dir(env)
        config_path = config_dir / "kilo.json"
        patch, extra_env = build_kilo_patch(env, config_dir, force_sync=parsed.force or mode == "--sync-config")

        if mode == "--sync-config":
            changed = write_kilo_config(config_path, patch)
            print(f"{'Synced' if changed else 'Up-to-date'} Kilo config at {config_path}")
            return 0

        preview = {
            "config_path": str(config_path),
            "kilo_config_content": patch if parsed.show_secrets else redact_secrets(patch),
            "extra_env": extra_env if parsed.show_secrets else {
                k: ("***" if any(tok in k.lower() for tok in ("key", "token", "secret")) else v)
                for k, v in extra_env.items()
            },
        }
        print(json.dumps(preview, indent=2))
        return 0

    is_utility = bool(args) and args[0] in UTILITY_COMMANDS
    if not is_utility:
        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings)
        config_dir = resolve_kilo_config_dir(env)
        config_path = config_dir / "kilo.json"
        patch, extra_env = build_kilo_patch(env, config_dir, force_sync=False)

        for k, v in extra_env.items():
            if v and not os.environ.get(k):
                os.environ[k] = v

        if patch:
            if env_bool(env, ("KILO_T3_WRITE_CONFIG",), False):
                try:
                    write_kilo_config(config_path, patch)
                except Exception:
                    pass
            else:
                existing_inline: dict = {}
                raw_inline = os.environ.get("KILO_CONFIG_CONTENT", "").strip()
                if raw_inline:
                    try:
                        parsed_inline = json.loads(raw_inline)
                        if isinstance(parsed_inline, dict):
                            existing_inline = parsed_inline
                    except Exception:
                        existing_inline = {}
                merged_inline = deep_merge_dicts(patch, existing_inline)
                os.environ["KILO_CONFIG_CONTENT"] = json.dumps(merged_inline, separators=(",", ":"))

    real_bin = find_real_binary()
    if os.name == "nt":
        return subprocess.call([real_bin, *args])

    os.execv(real_bin, [real_bin, *args])
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
