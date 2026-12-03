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

try:
    import fcntl
except ImportError:
    fcntl = None

T3CODE_HOME = Path(os.environ.get("T3CODE_HOME", Path.home() / ".t3"))
T3_SETTINGS_PATH = T3CODE_HOME / "userdata" / "settings.json"
SERVICE_ENV_PATH = T3CODE_HOME / "service.env"

WRAPPER_BASENAME = "pi-t3-wrapper"
CANDIDATE_INSTANCE_IDS = ("acpRegistry_pi", "pi-coding-agent", "pi")
DEFAULT_TTL_SECONDS = int(os.environ.get("PI_T3_TTL", "300"))
HTTP_TIMEOUT_SECONDS = float(os.environ.get("PI_T3_TIMEOUT", "3.0"))
EFFORT_SUFFIXES = ("none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra")
UTILITY_COMMANDS = frozenset({
    "--version",
    "-v",
    "--help",
    "-h",
    "help",
    "install",
    "remove",
    "update",
    "list",
    "config",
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

    explicit_id = os.environ.get("PI_T3_INSTANCE_ID", "").strip()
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


def resolve_pi_agent_dir(env: dict[str, str]) -> Path:
    explicit = env_first(env, ("PI_CODING_AGENT_DIR",))
    if explicit:
        return Path(os.path.expanduser(explicit)).resolve()
    return (Path.home() / ".pi" / "agent").resolve()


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


def fetch_gateway_models(base_url: str, api_key: str, api_type: str, env: dict[str, str]) -> list[str]:
    if not base_url or not env_bool(env, ("PI_T3_DISCOVERY",), True):
        return []
    custom_models = env_first(env, ("PI_T3_MODELS",))
    if custom_models:
        return [m.strip() for m in custom_models.split(",") if m.strip()]

    headers = {"Accept": "application/json", "User-Agent": "pi-t3-wrapper/1.0"}
    if api_type == "anthropic-messages":
        if api_key:
            headers["x-api-key"] = api_key
            headers["Authorization"] = f"Bearer {api_key}"
        headers["anthropic-version"] = "2023-06-01"
    elif api_key:
        headers["Authorization"] = f"Bearer {api_key}"

    models_url = env_first(env, ("PI_T3_MODELS_URL",))
    ids: list[str] = []
    try:
        if models_url:
            payload = http_get_json(models_url, headers)
            data = payload.get("data", []) if isinstance(payload, dict) else payload
            for item in data if isinstance(data, list) else []:
                mid = item.get("id") if isinstance(item, dict) else item
                if isinstance(mid, str) and mid.strip():
                    ids.append(mid.strip())
        elif is_fireworks_url(base_url):
            account = env_first(env, ("FIREWORKS_ACCOUNT", "PI_T3_FIREWORKS_ACCOUNT")) or "fireworks"
            page_token = ""
            while True:
                q = urllib.parse.urlencode({"pageSize": 200, **({"pageToken": page_token} if page_token else {})})
                url = f"https://api.fireworks.ai/v1/accounts/{urllib.parse.quote(account)}/models?{q}"
                payload = http_get_json(url, headers)
                items = payload.get("models", []) if isinstance(payload, dict) else []
                for item in items if isinstance(items, list) else []:
                    if not isinstance(item, dict):
                        continue
                    if item.get("supportsChat") is False:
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
        if mid not in seen:
            seen.add(mid)
            unique.append(mid)
    return unique


def collapse_model_ids(raw_ids: list[str], env: dict[str, str]) -> list[str]:
    if not env_bool(env, ("PI_T3_FILTER_MAIN_MODELS",), True):
        return raw_ids
    raw_set = set(raw_ids)
    kept: list[str] = []
    seen: set[str] = set()
    for mid in raw_ids:
        base, suffix = split_model_effort_suffix(mid)
        if suffix and base in raw_set:
            if base not in seen:
                seen.add(base)
                kept.append(base)
            continue
        if mid not in seen:
            seen.add(mid)
            kept.append(mid)
    return kept


def build_pi_plan(env: dict[str, str], agent_dir: Path, force_sync: bool = False) -> tuple[dict, dict[str, str], list[str]]:
    extra_env: dict[str, str] = {}
    cli_args: list[str] = []

    provider_hint = env_first(env, ("PI_T3_PROVIDER",)).lower() or "auto"
    openai_base = env_first(env, ("PI_BASE_URL", "PI_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL"))
    anthropic_base = env_first(env, ("ANTHROPIC_BASE_URL",))

    fireworks_key = env_first(env, ("FIREWORKS_API_KEY",))
    openai_key = env_first(env, ("PI_API_KEY", "PI_T3_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY"))
    anthropic_key = env_first(env, ("ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY"))
    model_override = env_first(env, ("PI_MODEL", "PI_T3_MODEL", "OPENAI_MODEL"))

    for key in ("OPENAI_API_KEY", "ANTHROPIC_API_KEY", "DEEPSEEK_API_KEY", "GEMINI_API_KEY", "OPENROUTER_API_KEY", "GROQ_API_KEY", "XAI_API_KEY", "MISTRAL_API_KEY", "HF_TOKEN", "PI_OFFLINE"):
        if env.get(key) and not os.environ.get(key):
            extra_env[key] = env[key]

    use_fireworks = (
        provider_hint == "fireworks"
        or (openai_base and is_fireworks_url(openai_base))
        or (anthropic_base and is_fireworks_url(anthropic_base))
        or (bool(fireworks_key) and not openai_base and not anthropic_base and provider_hint == "auto")
    )

    pid = ""
    base_url = ""
    api_type = "openai-completions"
    resolved_key = ""
    key_env_name = "PI_T3_RESOLVED_API_KEY"

    if use_fireworks:
        pid = env_first(env, ("PI_T3_PROVIDER_ID",)) or "fireworks"
        base_url = normalize_v1_base_url(openai_base or anthropic_base or "https://api.fireworks.ai/inference/v1")
        resolved_key = fireworks_key or openai_key or anthropic_key
        key_env_name = "FIREWORKS_API_KEY"
        if anthropic_base and not openai_base and provider_hint == "anthropic":
            api_type = "anthropic-messages"
        else:
            api_type = env_first(env, ("PI_T3_API_TYPE",)) or "openai-completions"
    elif anthropic_base and not openai_base and not is_official_anthropic_url(anthropic_base):
        pid = env_first(env, ("PI_T3_PROVIDER_ID",)) or "anthropic-custom"
        base_url = anthropic_base.strip().rstrip("/")
        resolved_key = anthropic_key or openai_key
        key_env_name = "ANTHROPIC_API_KEY"
        api_type = env_first(env, ("PI_T3_API_TYPE",)) or "anthropic-messages"
    elif openai_base and not is_official_openai_url(openai_base):
        pid = env_first(env, ("PI_T3_PROVIDER_ID",)) or "new-api"
        base_url = normalize_v1_base_url(openai_base)
        resolved_key = openai_key or anthropic_key or fireworks_key
        key_env_name = "PI_T3_RESOLVED_API_KEY"
        api_type = env_first(env, ("PI_T3_API_TYPE",)) or "openai-completions"
    else:
        if openai_key and not os.environ.get("OPENAI_API_KEY"):
            extra_env["OPENAI_API_KEY"] = openai_key
        if anthropic_key and not os.environ.get("ANTHROPIC_API_KEY"):
            extra_env["ANTHROPIC_API_KEY"] = anthropic_key
        if model_override:
            if "/" in model_override:
                p, m = model_override.split("/", 1)
                cli_args = ["--provider", p, "--model", m]
            else:
                cli_args = ["--model", model_override]
        return {}, extra_env, cli_args

    if resolved_key:
        extra_env[key_env_name] = resolved_key

    cache_path = agent_dir / ".t3_models_cache.json"
    cache = read_json_dict(cache_path)
    now = time.time()
    cache_fresh = (
        not force_sync
        and cache.get("provider_id") == pid
        and cache.get("base_url") == base_url
        and cache.get("api_type") == api_type
        and isinstance(cache.get("models"), list)
        and (now - float(cache.get("synced_at") or 0)) < max(0, DEFAULT_TTL_SECONDS)
    )

    model_ids: list[str] = []
    if cache_fresh:
        model_ids = [str(m) for m in cache["models"] if str(m).strip()]
    else:
        fetched = fetch_gateway_models(base_url, resolved_key, api_type, env)
        model_ids = collapse_model_ids(fetched, env)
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
                json.dumps(
                    {
                        "provider_id": pid,
                        "base_url": base_url,
                        "api_type": api_type,
                        "synced_at": now,
                        "models": model_ids,
                    },
                    indent=2,
                )
                + "\n",
            )
        except Exception:
            pass

    inline_key = env_bool(env, ("PI_T3_INLINE_KEY",), False)
    provider_obj: dict = {
        "baseUrl": base_url,
        "api": api_type,
        "models": [{"id": mid, "name": mid} for mid in model_ids],
    }
    if resolved_key:
        provider_obj["apiKey"] = resolved_key if inline_key else f"${key_env_name}"

    if target_model:
        cli_args = ["--provider", pid, "--model", target_model]

    patch = {"providers": {pid: provider_obj}}
    return patch, extra_env, cli_args


def redact_secrets(obj: object) -> object:
    if isinstance(obj, dict):
        return {
            k: ("***" if any(tok in k.lower() for tok in ("key", "token", "secret")) and not str(v).startswith("$") else redact_secrets(v))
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


def write_pi_models(models_path: Path, patch: dict) -> bool:
    if not patch:
        return False
    models_path.parent.mkdir(parents=True, exist_ok=True)
    lock_file = models_path.parent / ".models.json.lock"
    with open(lock_file, "w", encoding="utf-8") as lf:
        if fcntl is not None:
            try:
                fcntl.flock(lf.fileno(), fcntl.LOCK_EX)
            except OSError:
                pass
        existing = read_json_dict(models_path)
        merged = copy.deepcopy(existing)
        providers = merged.get("providers")
        if not isinstance(providers, dict):
            providers = {}
        for pid, pobj in patch.get("providers", {}).items():
            providers[pid] = pobj
        merged["providers"] = providers
        rendered = json.dumps(merged, indent=2) + "\n"
        if models_path.exists():
            try:
                if models_path.read_text(encoding="utf-8") == rendered:
                    return False
            except OSError:
                pass
        atomic_write_text(models_path, rendered, mode=0o600)
        return True


def is_same_file(a: Path, b: Path) -> bool:
    try:
        return os.path.samefile(a, b)
    except OSError:
        return os.path.realpath(a) == os.path.realpath(b)


def find_real_binary() -> str:
    self_path = Path(__file__).resolve()
    override = os.environ.get("PI_REAL_BIN", "").strip()
    if override and os.path.isfile(override):
        return override

    candidates: list[Path] = []
    if os.name == "nt":
        appdata = os.environ.get("APPDATA", "")
        localappdata = os.environ.get("LOCALAPPDATA", "")
        candidates.extend([
            Path.home() / ".local" / "bin" / "pi.exe",
            Path(localappdata) / "Programs" / "pi" / "pi.exe" if localappdata else Path(),
            Path(appdata) / "npm" / "pi.cmd" if appdata else Path(),
        ])
        for name in ("pi.exe", "pi.cmd", "pi"):
            found = shutil.which(name)
            if found:
                candidates.append(Path(found))
    else:
        candidates.extend([
            Path.home() / ".local" / "bin" / "pi",
            Path.home() / ".npm-global" / "bin" / "pi",
            Path("/opt/homebrew/bin/pi"),
            Path("/usr/local/bin/pi"),
            Path("/usr/bin/pi"),
        ])
        for directory in os.environ.get("PATH", "").split(os.pathsep):
            if directory:
                candidates.append(Path(directory) / "pi")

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

    raise FileNotFoundError("Could not locate real pi binary. Set PI_REAL_BIN to its full path.")


def main() -> int:
    args = sys.argv[1:]

    if args and args[0] in ("--sync-config", "--sync-models", "--print-config"):
        mode = args[0]
        parser = argparse.ArgumentParser(prog=f"{WRAPPER_BASENAME} {mode}")
        parser.add_argument("--force", action="store_true")
        parser.add_argument("--show-secrets", action="store_true")
        parsed = parser.parse_args(args[1:])

        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings)
        agent_dir = resolve_pi_agent_dir(env)
        models_path = agent_dir / "models.json"
        patch, extra_env, cli_args = build_pi_plan(env, agent_dir, force_sync=parsed.force or mode != "--print-config")

        if mode in ("--sync-config", "--sync-models"):
            changed = write_pi_models(models_path, patch)
            print(f"{'Synced' if changed else 'Up-to-date'} Pi models at {models_path}")
            return 0

        preview = {
            "models_path": str(models_path),
            "models_patch": patch if parsed.show_secrets else redact_secrets(patch),
            "extra_env": extra_env if parsed.show_secrets else {k: "***" for k in extra_env},
            "injected_args": cli_args,
        }
        print(json.dumps(preview, indent=2))
        return 0

    is_utility = bool(args) and args[0] in UTILITY_COMMANDS
    final_args = list(args)
    if not is_utility:
        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings)
        agent_dir = resolve_pi_agent_dir(env)
        models_path = agent_dir / "models.json"
        patch, extra_env, cli_args = build_pi_plan(env, agent_dir, force_sync=False)

        for k, v in extra_env.items():
            if v and not os.environ.get(k):
                os.environ[k] = v

        if patch and env_bool(env, ("PI_T3_WRITE_CONFIG",), True):
            try:
                write_pi_models(models_path, patch)
            except Exception:
                pass

        if cli_args and not any(a in ("--model", "-m", "--provider") or a.startswith("--model=") for a in args):
            final_args = [*cli_args, *final_args]

    real_bin = find_real_binary()
    if os.name == "nt":
        return subprocess.call([real_bin, *final_args])

    os.execv(real_bin, [real_bin, *final_args])
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
