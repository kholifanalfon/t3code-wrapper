@echo off & setlocal & (where python >nul 2>nul && (python -x "%~f0" %* & exit /b %errorlevel%) || (py -3 -x "%~f0" %* & exit /b %errorlevel%))
#!/usr/bin/env python3
import argparse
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

WRAPPER_BASENAME = "deerflow-t3-wrapper"
CANDIDATE_INSTANCE_IDS = ("acpRegistry_deerflow", "deerflow", "deer-flow")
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

    env_file = os.environ.get("DEER_FLOW_ENV_FILE", "").strip()
    if env_file:
        merged.update(parse_env_file(Path(os.path.expanduser(env_file))))

    explicit_id = os.environ.get("DEERFLOW_T3_INSTANCE_ID", "").strip()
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


def yaml_quote(value: str) -> str:
    escaped = value.replace("\\", "\\\\").replace('"', '\\"')
    return f'"{escaped}"'


def build_deerflow_plan(env: dict[str, str]) -> tuple[dict[str, str], str, Path]:
    extra_env: dict[str, str] = {}

    for passthrough in (
        "DEER_FLOW_ENV_FILE",
        "DEER_FLOW_CONFIG_PATH",
        "DEER_FLOW_PROJECT_ROOT",
        "DEER_FLOW_HOME",
        "DEER_FLOW_SKILLS_PATH",
        "DEER_FLOW_EXTENSIONS_CONFIG_PATH",
        "OPENAI_API_KEY",
        "DEEPSEEK_API_KEY",
        "MINIMAX_API_KEY",
        "ANTHROPIC_API_KEY",
        "GEMINI_API_KEY",
        "FIREWORKS_API_KEY",
        "TAVILY_API_KEY",
    ):
        if env.get(passthrough) and not os.environ.get(passthrough):
            extra_env[passthrough] = env[passthrough]

    deer_home = Path(os.path.expanduser(env_first(env, ("DEER_FLOW_HOME",)) or str(Path.home() / ".deer-flow"))).resolve()
    explicit_cfg = env_first(env, ("DEER_FLOW_CONFIG_PATH",))
    managed_cfg_path = Path(os.path.expanduser(explicit_cfg)).resolve() if explicit_cfg else (deer_home / "t3_config.yaml")

    openai_base = env_first(env, ("DEER_FLOW_BASE_URL", "DEERFLOW_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL"))
    fireworks_key = env_first(env, ("FIREWORKS_API_KEY",))
    openai_key = env_first(env, ("DEERFLOW_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY"))
    model = env_first(env, ("DEER_FLOW_MODEL", "DEERFLOW_MODEL", "OPENAI_MODEL"))

    yaml_content = ""
    if openai_base or fireworks_key:
        resolved_base = normalize_v1_base_url(openai_base or "https://api.fireworks.ai/inference/v1")
        resolved_key = openai_key or fireworks_key
        resolved_model = model or ("accounts/fireworks/models/deepseek-v3p2" if "fireworks.ai" in resolved_base.lower() else "gpt-4o")
        extra_env["OPENAI_BASE_URL"] = resolved_base
        if resolved_key:
            extra_env["OPENAI_API_KEY"] = resolved_key
            extra_env["DEER_FLOW_T3_API_KEY"] = resolved_key

        yaml_lines = [
            "models:",
            "  - name: t3-default",
            f"    display_name: {yaml_quote(resolved_model)}",
            "    use: langchain_openai:ChatOpenAI",
            f"    model: {yaml_quote(resolved_model)}",
            f"    base_url: {yaml_quote(resolved_base)}",
            "    api_key: $DEER_FLOW_T3_API_KEY",
            "    supports_thinking: true",
        ]
        yaml_content = "\n".join(yaml_lines) + "\n"
        if not explicit_cfg:
            extra_env["DEER_FLOW_CONFIG_PATH"] = str(managed_cfg_path)

    return extra_env, yaml_content, managed_cfg_path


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


def find_real_command(env: dict[str, str]) -> list[str]:
    self_path = Path(__file__).resolve()
    override = env_first(env, ("DEERFLOW_REAL_BIN", "DEER_FLOW_REAL_BIN"))
    if override and os.path.isfile(override):
        return [override]

    candidates: list[Path] = []
    if os.name == "nt":
        localappdata = os.environ.get("LOCALAPPDATA", "")
        for name in ("deerflow", "deer-flow"):
            candidates.extend([
                Path.home() / ".local" / "bin" / f"{name}.exe",
                Path(localappdata) / "Programs" / name / f"{name}.exe" if localappdata else Path(),
            ])
        for name in ("deerflow.exe", "deerflow.cmd", "deerflow", "deer-flow.exe", "deer-flow.cmd", "deer-flow"):
            found = shutil.which(name)
            if found:
                candidates.append(Path(found))
    else:
        for name in ("deerflow", "deer-flow"):
            candidates.extend([
                Path.home() / ".local" / "bin" / name,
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
        return [str(candidate)]

    project_root = env_first(env, ("DEER_FLOW_PROJECT_ROOT",))
    uv_bin = shutil.which("uv")
    if project_root and uv_bin and Path(os.path.expanduser(project_root)).is_dir():
        return [uv_bin, "run", "--directory", str(Path(os.path.expanduser(project_root)).resolve()), "deerflow"]

    raise FileNotFoundError("Could not locate real deerflow binary (or DEER_FLOW_PROJECT_ROOT + uv). Set DEERFLOW_REAL_BIN.")


def main() -> int:
    args = sys.argv[1:]

    if args and args[0] in ("--sync-config", "--print-config"):
        mode = args[0]
        parser = argparse.ArgumentParser(prog=f"{WRAPPER_BASENAME} {mode}")
        parser.add_argument("--show-secrets", action="store_true")
        parsed = parser.parse_args(args[1:])

        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings)
        extra_env, yaml_content, cfg_path = build_deerflow_plan(env)

        if mode == "--sync-config":
            if yaml_content:
                atomic_write_text(cfg_path, yaml_content, mode=0o600)
                print(f"Synced DeerFlow config at {cfg_path}")
            else:
                print("No custom DeerFlow gateway config to write.")
            return 0

        preview = extra_env if parsed.show_secrets else {
            k: ("***" if any(tok in k.lower() for tok in ("key", "token", "secret")) else v)
            for k, v in extra_env.items()
        }
        print(json.dumps({
            "config_path": str(cfg_path),
            "generated_yaml": yaml_content,
            "extra_env": preview,
        }, indent=2))
        return 0

    is_utility = bool(args) and args[0] in UTILITY_COMMANDS
    t3_settings = read_json_dict(T3_SETTINGS_PATH)
    env = resolve_runtime_env(t3_settings)
    if not is_utility:
        extra_env, yaml_content, cfg_path = build_deerflow_plan(env)
        for k, v in extra_env.items():
            if v and not os.environ.get(k):
                os.environ[k] = v
        if yaml_content and not env_first(env, ("DEER_FLOW_CONFIG_PATH",)) and env_bool(env, ("DEER_FLOW_T3_WRITE_CONFIG",), True):
            try:
                if not cfg_path.exists() or cfg_path.read_text(encoding="utf-8") != yaml_content:
                    atomic_write_text(cfg_path, yaml_content, mode=0o600)
            except Exception:
                pass

    cmd = find_real_command(env)
    if os.name == "nt":
        return subprocess.call([*cmd, *args])

    os.execv(cmd[0], [*cmd, *args])
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
