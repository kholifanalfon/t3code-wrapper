#!/usr/bin/env python3
"""Differential parity test: Python bin/*-t3-wrapper vs compiled Go t3-wrapper."""

from __future__ import annotations

import http.server
import json
import os
import shutil
import subprocess
import tempfile
import threading
from pathlib import Path

PRINT_CONFIG_AGENTS = [
    "aider",
    "cline",
    "crush",
    "deerflow",
    "dsh",
    "gemini",
    "goose",
    "hermes",
    "kilo",
    "muse",
    "opencode",
    "openhands",
    "pi",
    "qwen",
    "zcode",
]

SYNC_MODELS_AGENTS = ["claude", "codex"]
ALL_AGENTS = sorted(PRINT_CONFIG_AGENTS + SYNC_MODELS_AGENTS)


class MockModelsHandler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        payload = {
            "data": [
                {"id": "Hyperdata-DeepSeek-V4"},
                {"id": "Hyperdata-DeepSeek-V4-low"},
                {"id": "Hyperdata-DeepSeek-V4-high"},
                {"id": "Hyperdata-MiniMax-M3"},
            ]
        }
        raw = json.dumps(payload).encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def log_message(self, format, *args):
        return


def canonicalize(obj):
    if isinstance(obj, dict):
        return {k: canonicalize(v) for k, v in obj.items()}
    if isinstance(obj, list):
        return [canonicalize(x) for x in obj]
    if isinstance(obj, str):
        s = obj.strip()
        if (s.startswith("{") and s.endswith("}")) or (s.startswith("[") and s.endswith("]")):
            try:
                return canonicalize(json.loads(s))
            except Exception:
                return obj
    return obj


def build_go_binary(repo_root: Path, out_dir: Path) -> Path:
    go_bin = shutil.which("go") or str(Path.home() / ".local" / "go" / "bin" / "go")
    target = out_dir / "t3-wrapper"
    subprocess.run(
        [go_bin, "build", "-o", str(target), "./cmd/t3-wrapper"],
        cwd=str(repo_root),
        check=True,
    )
    for agent in ALL_AGENTS:
        link = out_dir / f"{agent}-t3-wrapper"
        if link.exists() or link.is_symlink():
            link.unlink()
        link.symlink_to(target.name)
    return target


def make_fixture_env(base_dir: Path, mock_url: str) -> dict[str, str]:
    home = base_dir / "home"
    t3_home = home / ".t3"
    (t3_home / "userdata").mkdir(parents=True, exist_ok=True)
    (home / ".codex").mkdir(parents=True, exist_ok=True)
    (home / ".claude").mkdir(parents=True, exist_ok=True)

    (t3_home / "service.env").write_text(
        "\n".join([
            f"OPENAI_BASE_URL={mock_url}/v1",
            "OPENAI_API_KEY=sk-test-openai-secret",
            f"ANTHROPIC_BASE_URL={mock_url}",
            "ANTHROPIC_AUTH_TOKEN=sk-test-anth-secret",
            f"GEMINI_BASE_URL={mock_url}/v1beta",
            "GEMINI_API_KEY=gm-test-secret",
            "GEMINI_MODEL=gemini-2.5-pro",
            "ZAI_API_KEY=zai-test-secret",
            "OPENAI_MODEL=Hyperdata-DeepSeek-V4",
            "CLAUDE_MODEL=Hyperdata-DeepSeek-V4",
            "OPENCODE_MODEL=Hyperdata-DeepSeek-V4",
            "KILO_MODEL=Hyperdata-DeepSeek-V4",
            "PI_MODEL=Hyperdata-DeepSeek-V4",
            "MUSE_MODEL=Hyperdata-DeepSeek-V4",
            "CLINE_MODEL=Hyperdata-DeepSeek-V4",
            "GOOSE_MODEL=Hyperdata-DeepSeek-V4",
            "AIDER_MODEL=Hyperdata-DeepSeek-V4",
            "CRUSH_MODEL=Hyperdata-DeepSeek-V4",
            "HERMES_MODEL=Hyperdata-DeepSeek-V4",
            "OPENHANDS_MODEL=Hyperdata-DeepSeek-V4",
            "DEER_FLOW_MODEL=Hyperdata-DeepSeek-V4",
            "QWEN_MODEL=Hyperdata-DeepSeek-V4",
            "DSH_MODEL=Hyperdata-DeepSeek-V4",
            "ZCODE_MODEL=Hyperdata-DeepSeek-V4",
        ]) + "\n",
        encoding="utf-8",
    )

    (t3_home / "userdata" / "settings.json").write_text(
        json.dumps({"providerInstances": {}}, indent=2) + "\n",
        encoding="utf-8",
    )

    return {
        "PATH": os.environ.get("PATH", "/usr/bin:/bin"),
        "HOME": str(home),
        "T3CODE_HOME": str(t3_home),
        "OPENAI_BASE_URL": f"{mock_url}/v1",
        "OPENAI_API_KEY": "sk-test-openai-secret",
        "ANTHROPIC_BASE_URL": mock_url,
        "ANTHROPIC_AUTH_TOKEN": "sk-test-anth-secret",
        "GEMINI_BASE_URL": f"{mock_url}/v1beta",
        "GEMINI_API_KEY": "gm-test-secret",
        "GEMINI_MODEL": "gemini-2.5-pro",
        "ZAI_API_KEY": "zai-test-secret",
        "OPENAI_MODEL": "Hyperdata-DeepSeek-V4",
    }


def run_print_config(exe: Path, env: dict[str, str], show_secrets: bool) -> dict:
    args = [str(exe), "--print-config"]
    if show_secrets:
        args.append("--show-secrets")
    proc = subprocess.run(args, env=env, capture_output=True, text=True)
    if proc.returncode != 0:
        raise RuntimeError(f"{exe} failed ({proc.returncode}): {proc.stderr}\nstdout: {proc.stdout}")
    return json.loads(proc.stdout)


def run_sync_models(exe: Path, env: dict[str, str], agent: str, base_dir: Path) -> dict:
    args = [str(exe), "--sync-models", "--force"]
    if agent == "claude":
        args.append("--hide-builtin")
    proc = subprocess.run(args, env=env, capture_output=True, text=True)
    if proc.returncode != 0:
        raise RuntimeError(f"{exe} --sync-models failed ({proc.returncode}): {proc.stderr}\nstdout: {proc.stdout}")
    if agent == "claude":
        target = base_dir / "home" / ".t3" / "userdata" / "settings.json"
    else:
        target = base_dir / "home" / ".codex" / "newapi_models.json"
    return json.loads(target.read_text(encoding="utf-8"))


def main() -> int:
    repo_root = Path(__file__).resolve().parent.parent

    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), MockModelsHandler)
    port = server.server_address[1]
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    mock_url = f"http://127.0.0.1:{port}"

    failures: list[str] = []
    try:
        with tempfile.TemporaryDirectory() as tmp:
            tmp_path = Path(tmp)
            go_dir = tmp_path / "go-bin"
            go_dir.mkdir()
            go_single = build_go_binary(repo_root, go_dir)

            for agent in PRINT_CONFIG_AGENTS:
                py_exe = repo_root / "bin" / f"{agent}-t3-wrapper"
                go_exe = go_dir / f"{agent}-t3-wrapper"

                for show_secrets in (False, True):
                    py_home = tmp_path / f"py-{agent}-{show_secrets}"
                    go_home = tmp_path / f"go-{agent}-{show_secrets}"
                    single_home = tmp_path / f"single-{agent}-{show_secrets}"

                    py_env = make_fixture_env(py_home, mock_url)
                    go_env = make_fixture_env(go_home, mock_url)
                    single_env = make_fixture_env(single_home, mock_url)
                    single_env["T3_WRAPPER_AGENT"] = agent

                    py_out = canonicalize(run_print_config(py_exe, py_env, show_secrets))
                    go_out = canonicalize(run_print_config(go_exe, go_env, show_secrets))
                    single_out = canonicalize(run_print_config(go_single, single_env, show_secrets))

                    py_str = json.dumps(py_out, sort_keys=True).replace(str(py_home / "home"), "<HOME>")
                    go_str = json.dumps(go_out, sort_keys=True).replace(str(go_home / "home"), "<HOME>")
                    single_str = json.dumps(single_out, sort_keys=True).replace(str(single_home / "home"), "<HOME>")

                    if py_str != go_str:
                        failures.append(
                            f"[{agent} show_secrets={show_secrets}] Python vs Go mismatch:\n"
                            f"  PY: {py_str}\n  GO: {go_str}"
                        )
                    elif go_str != single_str:
                        failures.append(
                            f"[{agent} show_secrets={show_secrets}] Multi-call vs T3_WRAPPER_AGENT mismatch:\n"
                            f"  MULTI : {go_str}\n  SINGLE: {single_str}"
                        )
                if not any(f"[{agent} " in fail for fail in failures):
                    print(f"PASS {agent:<10} (--print-config redacted + --show-secrets + T3_WRAPPER_AGENT)")

            for agent in SYNC_MODELS_AGENTS:
                py_exe = repo_root / "bin" / f"{agent}-t3-wrapper"
                go_exe = go_dir / f"{agent}-t3-wrapper"

                py_home = tmp_path / f"py-{agent}"
                go_home = tmp_path / f"go-{agent}"
                single_home = tmp_path / f"single-{agent}"

                py_env = make_fixture_env(py_home, mock_url)
                go_env = make_fixture_env(go_home, mock_url)
                single_env = make_fixture_env(single_home, mock_url)
                single_env["T3_WRAPPER_AGENT"] = agent

                py_out = run_sync_models(py_exe, py_env, agent, py_home)
                go_out = run_sync_models(go_exe, go_env, agent, go_home)
                single_out = run_sync_models(go_single, single_env, agent, single_home)

                py_str = json.dumps(py_out, sort_keys=True)
                go_str = json.dumps(go_out, sort_keys=True)
                single_str = json.dumps(single_out, sort_keys=True)

                if py_str != go_str:
                    failures.append(
                        f"[{agent} --sync-models] Python vs Go mismatch:\n"
                        f"  PY: {py_str}\n  GO: {go_str}"
                    )
                elif go_str != single_str:
                    failures.append(
                        f"[{agent} --sync-models] Multi-call vs T3_WRAPPER_AGENT mismatch:\n"
                        f"  MULTI : {go_str}\n  SINGLE: {single_str}"
                    )
                else:
                    print(f"PASS {agent:<10} (--sync-models --force + T3_WRAPPER_AGENT)")
    finally:
        server.shutdown()

    if failures:
        print("\nPARITY FAILURES:")
        for f in failures:
            print(f)
        return 1

    print(f"\nAll {len(ALL_AGENTS)} agents passed Python-vs-Go differential parity!")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
