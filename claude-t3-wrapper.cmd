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

DEFAULT_INSTANCE_ID = os.environ.get("CLAUDE_T3_INSTANCE_ID", "claudeAgent").strip() or "claudeAgent"
DEFAULT_TTL_SECONDS = int(os.environ.get("CLAUDE_T3_TTL", "300"))
HTTP_TIMEOUT_SECONDS = float(os.environ.get("CLAUDE_T3_TIMEOUT", "3.0"))
EFFORT_SUFFIXES = ("none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra")
DEFAULT_EFFORT_FALLBACK_ORDER = ("medium", "low", "high", "xhigh", "max", "minimal", "none", "ultra")
EFFORT_LABELS = {
    "none": "None",
    "minimal": "Minimal",
    "low": "Low",
    "medium": "Medium",
    "high": "High",
    "xhigh": "Extra High",
    "max": "Max",
    "ultra": "Ultra",
}
SCHEMA_VERSION = 2

BUILTIN_CLAUDE_MODELS = [
    "claude-fable-5-1",
    "claude-opus-5-5",
    "claude-sonnet-5-5",
    "claude-haiku-5-5",
    "claude-opus-4-6",
    "claude-sonnet-4-6",
    "claude-haiku-4-5",
]

DEFAULT_EFFORT_OPTIONS = [
    {"id": "low", "label": "Low"},
    {"id": "medium", "label": "Medium", "isDefault": True},
    {"id": "high", "label": "High"},
    {"id": "xhigh", "label": "Extra High"},
    {"id": "max", "label": "Max"},
]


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


def resolve_claude_home(t3_settings: dict, instance_id: str) -> Path:
    inst = t3_settings.get("providerInstances", {}).get(instance_id, {})
    cfg = inst.get("config", {}) if isinstance(inst, dict) else {}
    home_path = str(cfg.get("homePath", "") or "").strip()
    if home_path:
        return Path(os.path.expanduser(home_path)).resolve()
    env_dir = os.environ.get("CLAUDE_CONFIG_DIR", "").strip()
    if env_dir:
        return Path(os.path.expanduser(env_dir)).resolve()
    return (Path.home() / ".claude").resolve()


def resolve_runtime_env(t3_settings: dict, claude_home: Path, instance_id: str) -> dict[str, str]:
    merged: dict[str, str] = {}
    merged.update(parse_env_file(SERVICE_ENV_PATH))

    for filename in ("settings.json", "settings.local.json"):
        claude_cfg = read_json_dict(claude_home / filename)
        env_block = claude_cfg.get("env")
        if isinstance(env_block, dict):
            for k, v in env_block.items():
                if isinstance(v, str) and v.strip():
                    merged[str(k)] = v.strip()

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


def detect_provider_and_urls(env: dict[str, str]) -> tuple[str, str, list[str]]:
    explicit_models_url = env.get("CLAUDE_T3_MODELS_URL", "").strip()
    base_url = env.get("ANTHROPIC_BASE_URL", "").strip()
    provider_hint = env.get("CLAUDE_T3_PROVIDER", "auto").strip().lower()

    if explicit_models_url:
        kind = provider_hint if provider_hint in ("newapi", "fireworks") else "custom"
        return kind, base_url, [explicit_models_url]

    if not base_url:
        return "anthropic", "", []

    parsed = urllib.parse.urlparse(base_url)
    host = (parsed.hostname or "").lower()
    if not host or host == "api.anthropic.com":
        return "anthropic", base_url, []

    if provider_hint == "fireworks" or host.endswith("fireworks.ai"):
        account = env.get("CLAUDE_T3_FIREWORKS_ACCOUNT", "fireworks").strip() or "fireworks"
        urls = [
            f"https://api.fireworks.ai/v1/accounts/{urllib.parse.quote(account)}/models?filter=supports_serverless%3Dtrue&pageSize=200",
            "https://api.fireworks.ai/inference/v1/models",
        ]
        return "fireworks", base_url, urls

    clean = base_url.rstrip("/")
    for suffix in ("/v1/messages", "/v1"):
        if clean.endswith(suffix):
            clean = clean[: -len(suffix)]
            break
    return "newapi", base_url, [f"{clean}/v1/models"]


def resolve_api_key(env: dict[str, str], provider_kind: str) -> str:
    keys = ["ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY"]
    if provider_kind == "fireworks":
        keys.append("FIREWORKS_API_KEY")
    elif provider_kind in ("newapi", "custom"):
        keys.append("OPENAI_API_KEY")

    for name in keys:
        val = env.get(name, "").strip()
        if val:
            return val
    return ""


def fetch_models_from_url(url: str, api_key: str) -> list[dict]:
    entries: list[dict] = []
    seen_ids: set[str] = set()
    next_url: str | None = url

    for _ in range(5):
        req = urllib.request.Request(
            next_url,
            headers={
                "Authorization": f"Bearer {api_key}",
                "Accept": "application/json",
                "User-Agent": "claude-t3-wrapper/1.0",
            },
        )
        with urllib.request.urlopen(req, timeout=HTTP_TIMEOUT_SECONDS) as resp:
            payload = json.loads(resp.read().decode("utf-8"))

        if isinstance(payload, dict) and isinstance(payload.get("models"), list):
            for item in payload["models"]:
                if not isinstance(item, dict):
                    continue
                slug = str(item.get("name") or item.get("id") or "").strip()
                if not slug or slug in seen_ids:
                    continue
                display = str(item.get("displayName") or "").strip()
                if not display:
                    display = slug.split("/")[-1] if slug.startswith("accounts/") and "/models/" in slug else slug
                seen_ids.add(slug)
                entries.append({"slug": slug, "name": display})

            token = str(payload.get("nextPageToken") or "").strip()
            if token:
                sep = "&" if "?" in url else "?"
                next_url = f"{url}{sep}pageToken={urllib.parse.quote(token)}"
                continue
            break

        raw_list = payload.get("data", []) if isinstance(payload, dict) else (payload if isinstance(payload, list) else [])
        for item in raw_list:
            if isinstance(item, str):
                slug = item.strip()
                display = slug
            elif isinstance(item, dict):
                slug = str(item.get("id") or item.get("name") or "").strip()
                display = str(item.get("displayName") or item.get("display_name") or "").strip()
                if not display:
                    display = slug.split("/")[-1] if slug.startswith("accounts/") and "/models/" in slug else slug
            else:
                continue
            if slug and slug not in seen_ids:
                seen_ids.add(slug)
                entries.append({"slug": slug, "name": display})
        break

    return entries


def filter_main_models(entries: list[dict], strip_variants: bool = True) -> tuple[list[dict], dict[str, set[str]]]:
    if not strip_variants:
        return entries, {}

    id_set = {e["slug"] for e in entries}
    variants_by_base: dict[str, set[str]] = {}
    main_entries: list[dict] = []
    seen: set[str] = set()

    for entry in entries:
        model_id = entry["slug"]
        matched_variant = False
        for suffix in EFFORT_SUFFIXES:
            tag = f"-{suffix}"
            if model_id.endswith(tag):
                base = model_id[: -len(tag)]
                if base in id_set:
                    variants_by_base.setdefault(base, set()).add(suffix)
                    matched_variant = True
                    break
        if not matched_variant and model_id not in seen:
            seen.add(model_id)
            main_entries.append(entry)

    return main_entries, variants_by_base


def choose_default_effort(available_efforts: list[str], preferred_effort: str = "medium") -> str:
    if preferred_effort in available_efforts:
        return preferred_effort
    for candidate in DEFAULT_EFFORT_FALLBACK_ORDER:
        if candidate in available_efforts:
            return candidate
    return available_efforts[0] if available_efforts else ""


def build_custom_models(
    main_entries: list[dict],
    variants_by_base: dict[str, set[str]],
    include_effort: bool = True,
    reasoning_by_suffix: str = "auto",
) -> list[dict]:
    ordered = sorted(main_entries, key=lambda e: (e["name"].lower(), e["slug"].lower()))
    any_suffix_models = any(bool(v) for v in variants_by_base.values())
    use_suffix_only = (
        reasoning_by_suffix in ("1", "true", "always", "strict")
        or (reasoning_by_suffix == "auto" and any_suffix_models)
    )
    out: list[dict] = []

    for entry in ordered:
        slug = entry["slug"]
        item: dict = {
            "slug": slug,
            "name": entry["name"] or slug,
        }
        if include_effort:
            variants = variants_by_base.get(slug, set())
            if use_suffix_only:
                ordered_efforts = [eff for eff in EFFORT_SUFFIXES if eff in variants]
                if ordered_efforts:
                    default_eff = choose_default_effort(ordered_efforts)
                    options = []
                    for eff in ordered_efforts:
                        opt: dict = {
                            "id": eff,
                            "label": EFFORT_LABELS.get(eff, eff.capitalize()),
                        }
                        if eff == default_eff:
                            opt["isDefault"] = True
                        options.append(opt)
                else:
                    options = []
            else:
                options = copy.deepcopy(DEFAULT_EFFORT_OPTIONS)
                if variants:
                    has_max = any(opt["id"] == "max" for opt in options)
                    if "max" in variants and not has_max:
                        options.append({"id": "max", "label": "Max"})

            if options:
                item["capabilities"] = {
                    "optionDescriptors": [
                        {
                            "id": "effort",
                            "label": "Reasoning",
                            "type": "select",
                            "options": options,
                        }
                    ]
                }
        out.append(item)

    return out


def atomic_write_json(path: Path, data: dict, mode: int = 0o600) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    if path.exists():
        try:
            mode = path.stat().st_mode & 0o777
        except OSError:
            pass
    rendered = json.dumps(data, indent=2) + "\n"
    if path.exists():
        try:
            if path.read_text(encoding="utf-8") == rendered:
                os.utime(path, None)
                return
        except OSError:
            pass
    fd, tmp_path = tempfile.mkstemp(prefix=f".{path.name}.", suffix=".tmp", dir=str(path.parent))
    try:
        with os.fdopen(fd, "w", encoding="utf-8") as f:
            f.write(rendered)
        os.chmod(tmp_path, mode)
        os.replace(tmp_path, path)
    finally:
        if os.path.exists(tmp_path):
            os.unlink(tmp_path)


def extract_slug(item) -> str:
    if isinstance(item, str):
        return item.strip()
    if isinstance(item, dict):
        return str(item.get("slug") or "").strip()
    return ""


def merge_custom_models(existing_list: list, synced_models: list[dict], previous_managed: set[str]) -> list:
    synced_slugs = {m["slug"] for m in synced_models}
    manual_entries = []
    for item in existing_list:
        slug = extract_slug(item)
        if not slug:
            continue
        if slug not in previous_managed and slug not in synced_slugs:
            manual_entries.append(item)
    return [*manual_entries, *synced_models]


def update_t3_settings(
    t3_settings: dict,
    instance_id: str,
    synced_models: list[dict],
    previous_managed: set[str],
    hide_builtin: bool,
) -> dict:
    updated = copy.deepcopy(t3_settings)
    providers = updated.setdefault("providerInstances", {})
    inst = providers.setdefault(instance_id, {"driver": "claudeAgent", "config": {}})
    if not isinstance(inst, dict):
        inst = {"driver": "claudeAgent", "config": {}}
        providers[instance_id] = inst
    inst.setdefault("driver", "claudeAgent")
    cfg = inst.setdefault("config", {})
    if not isinstance(cfg, dict):
        cfg = {}
        inst["config"] = cfg

    existing_custom = cfg.get("customModels", [])
    if not isinstance(existing_custom, list):
        existing_custom = []

    cfg["customModels"] = merge_custom_models(existing_custom, synced_models, previous_managed)

    if hide_builtin:
        prefs = updated.setdefault("providerModelPreferences", {})
        inst_prefs = prefs.setdefault(instance_id, {"hiddenModels": [], "modelOrder": []})
        hidden = list(inst_prefs.get("hiddenModels", []))
        for slug in BUILTIN_CLAUDE_MODELS:
            if slug not in hidden:
                hidden.append(slug)
        inst_prefs["hiddenModels"] = hidden

    return updated


def sync_models(force: bool = False, ttl: int = DEFAULT_TTL_SECONDS, hide_builtin_flag: bool = False) -> bool:
    t3_settings = read_json_dict(T3_SETTINGS_PATH)
    claude_home = resolve_claude_home(t3_settings, DEFAULT_INSTANCE_ID)
    cache_path = claude_home / ".t3-models-sync.json"
    lock_path = claude_home / ".t3-models-sync.lock"

    env = resolve_runtime_env(t3_settings, claude_home, DEFAULT_INSTANCE_ID)
    provider_kind, base_url, model_urls = detect_provider_and_urls(env)
    if provider_kind == "anthropic" or not model_urls:
        return True

    strip_variants = env.get("CLAUDE_T3_FILTER_MAIN_MODELS", "1").strip() != "0"
    include_effort = env.get("CLAUDE_T3_WITH_EFFORT", "1").strip() != "0"
    reasoning_by_suffix = env.get("CLAUDE_T3_REASONING_BY_SUFFIX", "auto").strip().lower() or "auto"
    hide_builtin = hide_builtin_flag or env.get("CLAUDE_T3_HIDE_BUILTIN", "0").strip() == "1"

    def cache_is_fresh() -> bool:
        if force or not cache_path.exists():
            return False
        try:
            age = time.time() - cache_path.stat().st_mtime
        except OSError:
            return False
        if age >= ttl:
            return False
        cached = read_json_dict(cache_path)
        return (
            cached.get("schema_version") == SCHEMA_VERSION
            and cached.get("base_url") == base_url
            and cached.get("instance_id") == DEFAULT_INSTANCE_ID
            and cached.get("reasoning_by_suffix", "auto") == reasoning_by_suffix
            and cached.get("filter_main", True) == strip_variants
            and cached.get("include_effort", True) == include_effort
        )

    if cache_is_fresh():
        return True

    api_key = resolve_api_key(env, provider_kind)
    if not api_key:
        if force:
            print("Missing API token (ANTHROPIC_AUTH_TOKEN / ANTHROPIC_API_KEY).", file=sys.stderr)
        return cache_path.exists()

    claude_home.mkdir(parents=True, exist_ok=True)
    lock_fp = None
    if fcntl is not None:
        try:
            lock_fp = open(lock_path, "w", encoding="utf-8")
            fcntl.flock(lock_fp.fileno(), fcntl.LOCK_EX)
        except OSError:
            lock_fp = None

    try:
        if cache_is_fresh():
            return True

        raw_entries: list[dict] = []
        last_exc: Exception | None = None
        used_url = ""
        for url in model_urls:
            try:
                raw_entries = fetch_models_from_url(url, api_key)
                if raw_entries:
                    used_url = url
                    break
            except Exception as exc:
                last_exc = exc

        if not raw_entries:
            if force and last_exc is not None:
                print(f"Failed to fetch models from {model_urls[0]}: {last_exc}", file=sys.stderr)
            return cache_path.exists()

        main_entries, variants_by_base = filter_main_models(raw_entries, strip_variants=strip_variants)
        if not main_entries:
            return cache_path.exists()

        synced_models = build_custom_models(
            main_entries,
            variants_by_base,
            include_effort=include_effort,
            reasoning_by_suffix=reasoning_by_suffix,
        )
        cached_prev = read_json_dict(cache_path)
        previous_managed = set(cached_prev.get("managed_slugs", []))

        fresh_t3_settings = read_json_dict(T3_SETTINGS_PATH)
        updated_settings = update_t3_settings(
            fresh_t3_settings,
            DEFAULT_INSTANCE_ID,
            synced_models,
            previous_managed,
            hide_builtin,
        )

        if updated_settings != fresh_t3_settings:
            atomic_write_json(T3_SETTINGS_PATH, updated_settings, mode=0o664)

        cache_payload = {
            "schema_version": SCHEMA_VERSION,
            "synced_at": int(time.time()),
            "instance_id": DEFAULT_INSTANCE_ID,
            "provider_kind": provider_kind,
            "base_url": base_url,
            "models_url": used_url,
            "filter_main": strip_variants,
            "include_effort": include_effort,
            "reasoning_by_suffix": reasoning_by_suffix,
            "managed_slugs": [m["slug"] for m in synced_models],
        }
        atomic_write_json(cache_path, cache_payload, mode=0o600)
        return True
    finally:
        if lock_fp is not None:
            try:
                fcntl.flock(lock_fp.fileno(), fcntl.LOCK_UN)
                lock_fp.close()
            except OSError:
                pass


def is_same_file(a: Path, b: Path) -> bool:
    try:
        return os.path.samefile(a, b)
    except OSError:
        return os.path.realpath(a) == os.path.realpath(b)


def find_real_claude() -> str:
    self_path = Path(__file__).resolve()
    override = os.environ.get("CLAUDE_REAL_BIN", "").strip()
    if override and os.path.isfile(override):
        return override

    candidates: list[Path] = []
    if os.name == "nt":
        appdata = os.environ.get("APPDATA", "")
        localappdata = os.environ.get("LOCALAPPDATA", "")
        candidates.extend([
            Path.home() / ".local" / "bin" / "claude.exe",
            Path(localappdata) / "Programs" / "claude" / "claude.exe" if localappdata else Path(),
            Path(appdata) / "npm" / "claude.cmd" if appdata else Path(),
        ])
        for name in ("claude.exe", "claude.cmd", "claude"):
            found = shutil.which(name)
            if found:
                candidates.append(Path(found))
    else:
        candidates.extend([
            Path.home() / ".local" / "bin" / "claude",
            Path("/opt/homebrew/bin/claude"),
            Path("/usr/local/bin/claude"),
            Path("/usr/bin/claude"),
        ])
        for directory in os.environ.get("PATH", "").split(os.pathsep):
            if directory:
                candidates.append(Path(directory) / "claude")

    for candidate in candidates:
        if not str(candidate) or not candidate.is_file():
            continue
        if os.name != "nt" and not os.access(candidate, os.X_OK):
            continue
        if is_same_file(candidate, self_path):
            continue
        if candidate.stem.lower().startswith("claude-t3-wrapper"):
            continue
        return str(candidate)

    raise FileNotFoundError("Could not locate real claude binary. Set CLAUDE_REAL_BIN to its full path.")


def main() -> int:
    args = sys.argv[1:]

    if args and args[0] == "--sync-models":
        parser = argparse.ArgumentParser(prog="claude-t3-wrapper --sync-models")
        parser.add_argument("--force", action="store_true")
        parser.add_argument("--ttl", type=int, default=DEFAULT_TTL_SECONDS)
        parser.add_argument("--hide-builtin", action="store_true")
        parsed = parser.parse_args(args[1:])
        ok = sync_models(force=parsed.force, ttl=parsed.ttl, hide_builtin_flag=parsed.hide_builtin)
        return 0 if ok else 1

    if os.environ.get("CLAUDE_T3_WRAPPER_ACTIVE") != "1":
        os.environ["CLAUDE_T3_WRAPPER_ACTIVE"] = "1"
        try:
            sync_models(force=False)
        except Exception:
            pass

    real_claude = find_real_claude()
    if os.name == "nt":
        return subprocess.call([real_claude, *args])

    os.execv(real_claude, [real_claude, *args])
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
