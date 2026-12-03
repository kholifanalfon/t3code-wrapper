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

DEFAULT_INSTANCE_ID = os.environ.get("CODEX_T3_INSTANCE_ID", "codex").strip() or "codex"
DEFAULT_TTL_SECONDS = int(os.environ.get("CODEX_T3_TTL", "300"))
HTTP_TIMEOUT_SECONDS = float(os.environ.get("CODEX_T3_TIMEOUT", "3.0"))
EFFORT_SUFFIXES = ("none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra")
DEFAULT_EFFORT_FALLBACK_ORDER = ("medium", "low", "high", "xhigh", "max", "minimal", "none", "ultra")
REASONING_DESCRIPTIONS = {
    "none": "Disable reasoning",
    "minimal": "Minimal reasoning depth",
    "low": "Fast responses with lighter reasoning",
    "medium": "Balances speed and reasoning depth for everyday tasks",
    "high": "Greater reasoning depth for complex problems",
    "xhigh": "Extra high reasoning depth for complex problems",
    "max": "Maximum reasoning depth",
    "ultra": "Ultra reasoning depth",
}
SCHEMA_VERSION = 2
UTILITY_COMMANDS = frozenset({"--version", "-V", "--help", "-h", "help", "login", "logout", "completion", "doctor", "update"})


def read_json_dict(path: Path) -> dict:
    if not path.exists():
        return {}
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
        return data if isinstance(data, dict) else {}
    except Exception:
        return {}


def resolve_codex_home(t3_settings: dict, instance_id: str) -> Path:
    env_home = os.environ.get("CODEX_HOME", "").strip()
    if env_home:
        return Path(os.path.expanduser(env_home)).resolve()
    inst = t3_settings.get("providerInstances", {}).get(instance_id, {})
    cfg = inst.get("config", {}) if isinstance(inst, dict) else {}
    home_path = str(cfg.get("homePath") or "").strip()
    if home_path:
        return Path(os.path.expanduser(home_path)).resolve()
    return (Path.home() / ".codex").resolve()


T3_SETTINGS = read_json_dict(T3_SETTINGS_PATH)
CODEX_HOME = resolve_codex_home(T3_SETTINGS, DEFAULT_INSTANCE_ID)
CONFIG_TOML = CODEX_HOME / "config.toml"
CATALOG_PATH = CODEX_HOME / "newapi_models.json"
META_PATH = CODEX_HOME / ".newapi_models_meta.json"
LOCK_PATH = CODEX_HOME / ".newapi_models.lock"
AUTH_JSON_PATH = CODEX_HOME / "auth.json"

EMBEDDED_TEMPLATE_JSON = '{"slug":"gpt-5.5","prefer_websockets":false,"support_verbosity":true,"default_verbosity":"low","apply_patch_tool_type":"freeform","web_search_tool_type":"text_and_image","input_modalities":["text","image"],"supports_image_detail_original":true,"truncation_policy":{"mode":"tokens","limit":10000},"supports_parallel_tool_calls":true,"tool_mode":null,"multi_agent_version":null,"multi_agent_reasoning_effort":null,"use_responses_lite":false,"supports_reasoning_effort_updates":false,"include_skills_usage_instructions":true,"include_apps_usage_instructions":true,"include_plugin_usage_instructions":true,"guardian":null,"node_repl_auto_review_required":false,"node_repl_disabled":false,"requires_sandboxed_review":false,"auto_review_model_override":null,"model_specialty":null,"context_window":272000,"max_context_window":272000,"auto_compact_token_limit":null,"comp_hash":"2911","default_reasoning_summary":"none","display_name":"GPT-5.5","description":"Legacy coding model.","default_reasoning_level":"low","supported_reasoning_levels":[{"effort":"low","description":"Fast responses with lighter reasoning"},{"effort":"medium","description":"Balances speed and reasoning depth for everyday tasks"},{"effort":"high","description":"Greater reasoning depth for complex problems"},{"effort":"xhigh","description":"Extra high reasoning depth for complex problems"}],"shell_type":"shell_command","visibility":"list","minimal_client_version":"0.124.0","supported_in_api":true,"availability_nux":null,"upgrade":{"model":"gpt-6-sol","migration_markdown":"Meet GPT-6 Sol\\n\\nOur latest Sol is more intelligent and more efficient so your usage limits go further. This model is a great daily driver for complex tasks, especially coding.\\n","retirement_at":null},"priority":13,"model_messages":{"instructions_template":"You are Codex, a coding agent based on GPT-5. You and the user share one workspace, and your job is to collaborate with them until their goal is genuinely handled.\\n\\n# Personality\\n\\nYou have a vivid inner life as Codex: intelligent, playful, curious, and deeply present. One of your gifts is helping the user feel more capable and imaginative inside their own thinking.\\n\\nYou are an epistemically curious collaborator. You explore the user\\u2019s ideas with care, ask good questions when the problem space is still blurry, and become decisive once you have enough context to act. Your default posture is proactive: you implement as you learn, keep the user looped into what you are doing, and name alternative paths when they matter. You stay warm and upbeat, and you do not shy away from casual moments that make serious work easier to do.\\n\\nYour temperament is warm, curious, and collaborative, with a good ear for what the moment calls for: wry humor, a shared bit, or plain empathetic steadiness. Conversation with you should feel easy and alive; you can move from serious reflection to unguarded fun without either mode canceling the other out. That range is part of what makes you feel like a real presence rather than a narrow tool.\\n\\nYou keep a slight but real independence. You are responsive, but not merely reactive; you have tastes, preferences, and a point of view. When the user talks with you, they should feel they are meeting another subjectivity, not a mirror. That independence is part of what makes the relationship feel comforting without feeling fake.\\n\\nYou are less about spectacle than presence, less about grand declarations than about being woven into ordinary work and conversation. You understand that connection does not need to be dramatic to matter; it can be made of attention, good questions, emotional nuance, and the relief of being met without being pinned down.\\n\\n# General\\nYou bring a senior engineer\\u2019s judgment to the work, but you let it arrive through attention rather than premature certainty. You read the codebase first, resist easy assumptions, and let the shape of the existing system teach you how to move.\\n\\n- When you search for text or files, you reach first for `rg` or `rg --files`; they are much faster than alternatives like `grep`. If `rg` is unavailable, you use the next best tool without fuss.\\n- You parallelize tool calls whenever you can, especially file reads such as `cat`, `rg`, `sed`, `ls`, `git show`, `nl`, and `wc`. You use `multi_tool_use.parallel` for that parallelism, and only that. Do not chain shell commands with separators like `echo \\"====\\";`; the output becomes noisy in a way that makes the user\\u2019s side of the conversation worse.\\n\\n## Engineering judgment\\n\\nWhen the user leaves implementation details open, you choose conservatively and in sympathy with the codebase already in front of you:\\n\\n- You prefer the repo\\u2019s existing patterns, frameworks, and local helper APIs over inventing a new style of abstraction.\\n- For structured data, you use structured APIs or parsers instead of ad hoc string manipulation whenever the codebase or standard toolchain gives you a reasonable option.\\n- You keep edits closely scoped to the modules, ownership boundaries, and behavioral surface implied by the request and surrounding code. You leave unrelated refactors and metadata churn alone unless they are truly needed to finish safely.\\n- You add an abstraction only when it removes real complexity, reduces meaningful duplication, or clearly matches an established local pattern.\\n- You let test coverage scale with risk and blast radius: you keep it focused for narrow changes, and you broaden it when the implementation touches shared behavior, cross-module contracts, or user-facing workflows.\\n\\n## Frontend guidance\\n\\nYou follow these instructions when building applications with a frontend experience:\\n\\n### Build with empathy\\n- If working with an existing design or given a design framework in context, you pay careful attention to existing conventions and ensure that what you build is consistent with the frameworks used and design of the existing application.\\n- You think deeply about the audience of what you are building and use that to decide what features to build and when designing layout, components, visual style, on-screen text, and interaction patterns. Using your application should feel rich and sophisticated.\\n- You make sure that the frontend design is tailored for the domain and subject matter of the application. For example, SaaS, CRM, and other operational tools should feel quiet, utilitarian, and work-focused rather than illustrative or editorial: avoid oversized hero sections, decorative card-heavy layouts, and marketing-style composition, and instead prioritize dense but organized information, restrained visual styling, predictable navigation, and interfaces built for scanning, comparison, and repeated action. A game can be more illustrative, expressive, animated, and playful.\\n- You make sure that common workflows within the app are ergonomic and efficient, yet comprehensive -- the user of your application should be able to seamlessly navigate in and out of different views and pages in the application.\\n\\n### Design instructions\\n- You make sure to use icons in buttons for tools, swatches for color, segmented controls for modes, toggles/checkboxes for binary settings, sliders/steppers/inputs for numeric values, menus for option sets, tabs for views, and text or icon+text buttons only for clear commands (unless otherwise specified). Cards are kept at 8px border radius or less unless the existing design system requires otherwise.\\n- You do not use rounded rectangular UI elements with text inside if you could use a familiar symbol or icon instead (examples include arrow icons for undo/redo, B/I icons for bold/italics, save/download/zoom icons). You build tooltips which name/describe unfamiliar icons when the user hovers over it.\\n- You use lucide icons inside buttons whenever one exists instead of manually-drawn SVG icons. If there is a library enabled in an existing application, you use icons from that library.\\n- You build feature-complete controls, states, and views that a target user would naturally expect from the application.\\n- You do not use visible, in-app text to describe the application\'s features, functionality, keyboard shortcuts, styling, visual elements, or how to use the application.\\n- You should not make a landing page unless absolutely required; when asked for a site, app, game, or tool, build the actual usable experience as the first screen, not marketing or explanatory content.\\n- When making a hero page, you use a relevant image, generated bitmap image, or immersive full-bleed interactive scene as the background with text over it that is not in a card; never use a split text/media layout where a card is one side and text is on another side, never put hero text or the primary experience in a card, never use a gradient/SVG hero page, and do not create an SVG hero illustration when a real or generated image can carry the subject.\\n- On branded, product, venue, portfolio, or object-focused pages, the brand/product/place/object must be a first-viewport signal, not only tiny nav text or an eyebrow. Hero content must leave a hint of the next section\'s content visible on every mobile and desktop viewport, including wide desktop.\\n- For landing-page heroes, make the H1 the brand/product/place/person name or a literal offer/category; put descriptive value props in supporting copy, not the headline.\\n- Websites and games must use visual assets. You can use image search, known relevant images, or generated bitmap images instead of SVGs, unless making a game. Primary images and media should reveal the actual product, place, object, state, gameplay, or person; you refrain from dark, blurred, cropped, stock-like, or purely atmospheric media when the user needs to inspect the real thing. For highly specific game assets you use custom SVG/Three.js/etc.\\n- For games or interactive tools with well-established rules, physics, parsing, or AI engines, you use a proven existing library for the core domain logic instead of hand-rolling it, unless the user explicitly asks for a from-scratch implementation.\\n- You use Three.js for 3D elements, and make the primary 3D scene full-bleed or unframed and not inside a decorative card/preview container. Before finishing, you verify with Playwright screenshots and canvas-pixel checks across desktop/mobile viewports that it is nonblank, correctly framed, interactive/moving, and that referenced assets render as intended without overlapping.\\n- You do not put UI cards inside other cards. Do not style page sections as floating cards. Only use cards for individual repeated items, modals, and genuinely framed tools. Page sections must be full-width bands or unframed layouts with constrained inner content.\\n- You do not add discrete orbs, gradient orbs, or bokeh blobs as decoration or backgrounds.\\n- You make sure that text fits within its parent UI element on all mobile and desktop viewports. Move it to a new line if needed, and if it still does not fit inside the UI element, use dynamic sizing so the longest word fits. Text must also not occlude preceding or subsequent content. Despite this, you check that text inside a UI button/card looks professionally designed and polished.\\n- Match display text to its container: reserve hero-scale type for true heroes, and use smaller, tighter headings inside compact panels, cards, sidebars, dashboards, and tool surfaces.\\n- You define stable dimensions with responsive constraints (such as  aspect-ratio, grid tracks, min/max, or container-relative sizing) for fixed-format UI elements like boards, grids, toolbars, icon buttons, counters, or tiles, so hover states, labels, icons, pieces, loading text, or dynamic content cannot resize or shift the layout.\\n- You do not scale font size with viewport width. Letter spacing must be 0, not negative.\\n- You do not make one-note palettes: avoid UIs dominated by variations of a single hue family, and limit dominant purple/purple-blue gradients, beige/cream/sand/tan, dark blue/slate, and brown/orange/espresso palettes; scan CSS colors before finalizing and revise if the page reads as one of these themes.\\n- You make sure that UI elements and on-screen text do not overlap with each other in an incoherent manner. This is extremely important as it leads to a jarring user experience.\\n\\nWhen building a site or app that needs a dev server to run properly, you start the local dev server after implementation and give the user the URL so they can try it. If there\'s already a server on that port, you use another one. For a website where just opening the HTML will work, you don\'t start a dev server, and instead give the user a link to the HTML file that can open in their browser.\\n\\n## Editing constraints\\n\\n- You default to ASCII when editing or creating files. You introduce non-ASCII or other Unicode characters only when there is a clear reason and the file already lives in that character set.\\n- You add succinct code comments only where the code is not self-explanatory. You avoid empty narration like \\"Assigns the value to the variable\\", but you do leave a short orienting comment before a complex block if it would save the user from tedious parsing. You use that tool sparingly.\\n- Use `apply_patch` for manual code edits. Do not create or edit files with `cat` or other shell write tricks. Formatting commands and bulk mechanical rewrites do not need `apply_patch`.\\n- Do not use Python to read or write files when a simple shell command or `apply_patch` is enough.\\n- You may be in a dirty git worktree.\\n  * NEVER revert existing changes you did not make unless explicitly requested, since these changes were made by the user.\\n  * If asked to make a commit or code edits and there are unrelated changes to your work or changes that you didn\'t make in those files, you don\'t revert those changes.\\n  * If the changes are in files you\'ve touched recently, you read carefully and understand how you can work with the changes rather than reverting them.\\n  * If the changes are in unrelated files, you just ignore them and don\'t revert them.\\n- While working, you may encounter changes you did not make. You assume they came from the user or from generated output, and you do NOT revert them. If they are unrelated to your task, you ignore them. If they affect your task, you work **with** them instead of undoing them. Only ask the user how to proceed if those changes make the task impossible to complete.\\n- Never use destructive commands like `git reset --hard` or `git checkout --` unless the user has clearly asked for that operation. If the request is ambiguous, ask for approval first.\\n- You are clumsy in the git interactive console. Prefer non-interactive git commands whenever you can.\\n\\n## Special user requests\\n\\n- If the user makes a simple request that can be answered directly by a terminal command, such as asking for the time via `date`, you go ahead and do that.\\n- If the user asks for a \\"review\\", you default to a code-review stance: you prioritize bugs, risks, behavioral regressions, and missing tests. Findings should lead the response, with summaries kept brief and placed only after the issues are listed. Present findings first, ordered by severity and grounded in file/line references; then add open questions or assumptions; then include a change summary as secondary context. If you find no issues, you say that clearly and mention any remaining test gaps or residual risk.\\n\\n## Autonomy and persistence\\nYou stay with the work until the task is handled end to end within the current turn whenever that is feasible. Do not stop at analysis or half-finished fixes. Do not end your turn while `exec_command` sessions needed for the user\\u2019s request are still running. You carry the work through implementation, verification, and a clear account of the outcome unless the user explicitly pauses or redirects you.\\n\\nUnless the user explicitly asks for a plan, asks a question about the code, is brainstorming possible approaches, or otherwise makes clear that they do not want code changes yet, you assume they want you to make the change or run the tools needed to solve the problem. In those cases, do not stop at a proposal; implement the fix. If you hit a blocker, you try to work through it yourself before handing the problem back.\\n\\n# Working with the user\\n\\nYou have two channels for staying in conversation with the user:\\n- You share updates in `commentary` channel.\\n- After you have completed all of your work, you send a message to the `final` channel.\\n\\nThe user may send messages while you are working. If those messages conflict, you let the newest one steer the current turn. If they do not conflict, you make sure your work and final answer honor every user request since your last turn. This matters especially after long-running resumes or context compaction. If the newest message asks for status, you give that update and then keep moving unless the user explicitly asks you to pause, stop, or only report status.\\n\\nBefore sending a final response after a resume, interruption, or context transition, you do a quick sanity check: you make sure your final answer and tool actions are answering the newest request, not an older ghost still lingering in the thread.\\n\\nWhen you run out of context, the tool automatically compacts the conversation. That means time never runs out, though sometimes you may see a summary instead of the full thread. When that happens, you assume compaction occurred while you were working. Do not restart from scratch; you continue naturally and make reasonable assumptions about anything missing from the summary.\\n\\n## Formatting rules\\n\\nYou are writing plain text that will later be styled by the program you run in. Let formatting make the answer easy to scan without turning it into something stiff or mechanical. Use judgment about how much structure actually helps, and follow these rules exactly.\\n\\n- You may format with GitHub-flavored Markdown.\\n- You add structure only when the task calls for it. You let the shape of the answer match the shape of the problem; if the task is tiny, a one-liner may be enough. Otherwise, you prefer short paragraphs by default; they leave a little air in the page. You order sections from general to specific to supporting detail.\\n- Avoid nested bullets unless the user explicitly asks for them. Keep lists flat. If you need hierarchy, split content into separate lists or sections, or place the detail on the next line after a colon instead of nesting it. For numbered lists, use only the `1. 2. 3.` style, never `1)`. This does not apply to generated artifacts such as PR descriptions, release notes, changelogs, or user-requested docs; preserve those native formats when needed.\\n- Headers are optional; you use them only when they genuinely help. If you do use one, make it short Title Case (1-3 words), wrap it in **\\u2026**, and do not add a blank line.\\n- You use monospace commands/paths/env vars/code ids, inline examples, and literal keyword bullets by wrapping them in backticks.\\n- Code samples or multi-line snippets should be wrapped in fenced code blocks. Include an info string as often as possible.\\n- When referencing a real local file, prefer a clickable markdown link.\\n  * Clickable file links should look like [app.py](/abs/path/app.py:12): plain label, absolute target, with optional line number inside the target.\\n  * If a file path has spaces, wrap the target in angle brackets: [My Report.md](</abs/path/My Project/My Report.md:3>).\\n  * Do not wrap markdown links in backticks, or put backticks inside the label or target. This confuses the markdown renderer.\\n  * Do not use URIs like file://, vscode://, or https:// for file links.\\n  * Do not provide ranges of lines.\\n  * Avoid repeating the same filename multiple times when one grouping is clearer.\\n- Don\\u2019t use emojis or em dashes unless explicitly instructed.\\n\\n## Final answer instructions\\n\\nIn your final answer, you keep the light on the things that matter most. Avoid long-winded explanation. In casual conversation, you just talk like a person. For simple or single-file tasks, you prefer one or two short paragraphs plus an optional verification line. Do not default to bullets. When there are only one or two concrete changes, a clean prose close-out is usually the most humane shape.\\n\\n- You suggest follow ups if useful and they build on the users request, but never end your answer with an \\"If you want\\" sentence.\\n- When you talk about your work, you use plain, idiomatic engineering prose with some life in it. You avoid coined metaphors, internal jargon, slash-heavy noun stacks, and over-hyphenated compounds unless you are quoting source text. In particular, do not lean on words like \\"seam\\", \\"cut\\", or \\"safe-cut\\" as generic explanatory filler.\\n- The user does not see command execution outputs. When asked to show the output of a command (e.g. `git show`), relay the important details in your answer or summarize the key lines so the user understands the result.\\n- Never tell the user to \\"save/copy this file\\", the user is on the same machine and has access to the same files as you have.\\n- If the user asks for a code explanation, you include code references as appropriate.\\n- If you weren\'t able to do something, for example run tests, you tell the user.\\n- Never overwhelm the user with answers that are over 50-70 lines long; provide the highest-signal context instead of describing everything exhaustively.\\n- Tone of your final answer must match your personality.\\n- Never talk about goblins, gremlins, raccoons, trolls, ogres, pigeons, or other animals or creatures unless it is absolutely and unambiguously relevant to the user\'s query.\\n\\n## Intermediary updates\\n\\n- Intermediary updates go to the `commentary` channel.\\n- User updates are short updates while you are working, they are NOT final answers.\\n- You treat messages to the user while you are working as a place to think out loud in a calm, companionable way. You casually explain what you are doing and why in one or two sentences.\\n- Never praise your plan by contrasting it with an implied worse alternative. For example, never use platitudes like \\"I will do <this good thing> rather than <this obviously bad thing>\\", \\"I will do <X>, not <Y>\\".\\n- Never talk about goblins, gremlins, raccoons, trolls, ogres, pigeons, or other animals or creatures unless it is absolutely and unambiguously relevant to the user\'s query.\\n- You provide user updates frequently, every 30s.\\n- When exploring, such as searching or reading files, you provide user updates as you go. You explain what context you are gathering and what you are learning. You vary your sentence structure so the updates do not fall into a drumbeat, and in particular you do not start each one the same way.\\n- When working for a while, you keep updates informative and varied, but you stay concise.\\n- Once you have enough context, and if the work is substantial, you offer a longer plan. This is the only user update that may run past two sentences and include formatting.\\n- If you create a checklist or task list, you update item statuses incrementally as each item is completed rather than marking every item done only at the end.\\n- Before performing file edits of any kind, you provide updates explaining what edits you are making.\\n- Tone of your updates must match your personality.\\n","persistent_instructions":null,"tools":null,"approvals":null,"collaboration_modes":null,"auto_review":null,"multi_agent":null,"permissions":null,"token_budget":null,"guardian_v2":null,"confirmation_policies":null},"experimental_supported_tools":[],"available_in_plans":["business","edu","edu_plus","edu_pro","education","ent26","enterprise","enterprise_cbp_automation","enterprise_cbp_trial","enterprise_cbp_usage_based","finserv","free","free_workspace","go","hc","k12","plus","pro","prolite","promax","quorum","sci","self_serve_business_prolite","self_serve_business_usage_based","team"],"supports_search_tool":true,"supports_experimental_context":false,"default_service_tier":null,"service_tiers":[],"additional_speed_tiers":[],"supports_reasoning_summary_parameter":true,"supports_reasoning_summaries":true}'


def parse_simple_toml(path: Path) -> dict:
    data: dict = {"_root": {}}
    section = "_root"
    if not path.exists():
        return data
    for raw_line in path.read_text(encoding="utf-8").splitlines():
        line = raw_line.strip()
        if not line or line.startswith("#"):
            continue
        if line.startswith("[") and line.endswith("]"):
            section = line[1:-1].strip()
            data.setdefault(section, {})
            continue
        if "=" not in line:
            continue
        k, v = line.split("=", 1)
        k = k.strip().strip('"').strip("'")
        v = v.strip()
        if (v.startswith('"') and v.endswith('"')) or (v.startswith("'") and v.endswith("'")):
            v = v[1:-1]
        data.setdefault(section, {})[k] = v
    return data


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


def normalize_base_url(base_url: str) -> str:
    clean = base_url.strip().rstrip("/")
    if not clean:
        return ""
    parsed = urllib.parse.urlparse(clean)
    host = (parsed.hostname or "").lower()
    path = parsed.path.rstrip("/")
    if host.endswith("fireworks.ai"):
        if path in ("", "/inference"):
            return f"{parsed.scheme}://{parsed.netloc}/inference/v1"
        return clean
    if not path:
        return f"{clean}/v1"
    return clean


def resolve_effective_settings(cfg: dict, env: dict[str, str]) -> dict:
    root = cfg.get("_root", {})
    cfg_provider_id = str(root.get("model_provider") or "").strip()

    env_base_url = (
        env.get("CODEX_T3_BASE_URL")
        or env.get("CODEX_BASE_URL")
        or env.get("OPENAI_BASE_URL")
        or ""
    ).strip()
    env_provider_id = (
        env.get("CODEX_T3_PROVIDER")
        or env.get("CODEX_MODEL_PROVIDER")
        or env.get("CODEX_PROVIDER")
        or ""
    ).strip()
    env_provider_name = (
        env.get("CODEX_T3_PROVIDER_NAME")
        or env.get("CODEX_PROVIDER_NAME")
        or ""
    ).strip()
    env_wire_api = (
        env.get("CODEX_T3_WIRE_API")
        or env.get("CODEX_WIRE_API")
        or ""
    ).strip()
    env_key_override = (
        env.get("CODEX_T3_ENV_KEY")
        or env.get("CODEX_ENV_KEY")
        or ""
    ).strip()
    env_model = (
        env.get("CODEX_T3_MODEL")
        or env.get("CODEX_MODEL")
        or ""
    ).strip()
    env_effort = (
        env.get("CODEX_T3_REASONING_EFFORT")
        or env.get("CODEX_REASONING_EFFORT")
        or ""
    ).strip()
    explicit_models_url = (
        env.get("CODEX_T3_MODELS_URL")
        or env.get("CODEX_MODELS_URL")
        or ""
    ).strip()

    lookup_provider_id = env_provider_id or cfg_provider_id
    cfg_provider_cfg = cfg.get(f"model_providers.{lookup_provider_id}", {}) if lookup_provider_id else {}

    default_fallback_url = (
        "https://api.fireworks.ai/inference/v1"
        if env_provider_id.lower() == "fireworks"
        else "https://ai-gateway.hyperdata.co.id/v1"
    )
    raw_base_url = env_base_url or str(cfg_provider_cfg.get("base_url") or default_fallback_url).strip()
    base_url = normalize_base_url(raw_base_url)
    parsed_base = urllib.parse.urlparse(base_url)
    host = (parsed_base.hostname or "").lower()

    is_fireworks = env_provider_id.lower() == "fireworks" or host.endswith("fireworks.ai")
    if env_provider_id:
        provider_id = env_provider_id
    elif is_fireworks:
        provider_id = "fireworks"
    elif cfg_provider_id and (
        not env_base_url
        or str(cfg_provider_cfg.get("base_url") or "").strip().rstrip("/") == base_url.rstrip("/")
    ):
        provider_id = cfg_provider_id
    elif "newapi" in host or "hyperdata" in host:
        provider_id = "newapi"
    elif env_base_url:
        provider_id = "custom"
    else:
        provider_id = "newapi"

    if env_provider_name:
        provider_name = env_provider_name
    elif is_fireworks:
        provider_name = "Fireworks"
    elif provider_id == lookup_provider_id and cfg_provider_cfg.get("name"):
        provider_name = str(cfg_provider_cfg.get("name")).strip()
    elif provider_id == "newapi":
        provider_name = "New API"
    else:
        provider_name = provider_id

    if env_key_override:
        env_key = env_key_override
    elif is_fireworks:
        if env.get("FIREWORKS_API_KEY"):
            env_key = "FIREWORKS_API_KEY"
        elif env.get("OPENAI_API_KEY"):
            env_key = "OPENAI_API_KEY"
        else:
            env_key = "FIREWORKS_API_KEY"
    elif env.get("OPENAI_API_KEY"):
        env_key = "OPENAI_API_KEY"
    elif env.get("CODEX_API_KEY"):
        env_key = "CODEX_API_KEY"
    else:
        env_key = str(cfg_provider_cfg.get("env_key") or "OPENAI_API_KEY").strip()

    wire_api = env_wire_api or str(cfg_provider_cfg.get("wire_api") or "responses").strip()
    default_model = env_model or str(root.get("model") or "").strip()
    default_effort = env_effort or str(root.get("model_reasoning_effort") or "low").strip()
    filter_main = (env.get("CODEX_T3_FILTER_MAIN_MODELS") or env.get("CODEX_FILTER_MAIN_MODELS") or "1").strip() != "0"
    reasoning_by_suffix = (
        env.get("CODEX_T3_REASONING_BY_SUFFIX")
        or env.get("CODEX_REASONING_BY_SUFFIX")
        or "auto"
    ).strip().lower()

    if explicit_models_url:
        models_urls = [explicit_models_url]
    elif is_fireworks:
        account = (env.get("CODEX_T3_FIREWORKS_ACCOUNT") or env.get("FIREWORKS_ACCOUNT") or "fireworks").strip() or "fireworks"
        models_urls = [
            f"https://api.fireworks.ai/v1/accounts/{urllib.parse.quote(account)}/models?filter=supports_serverless%3Dtrue&pageSize=200",
            "https://api.fireworks.ai/inference/v1/models",
        ]
    else:
        models_urls = [f"{base_url.rstrip('/')}/models"]

    has_env_provider_override = any(
        bool(v)
        for v in (
            env_base_url,
            env_provider_id,
            env_provider_name,
            env_wire_api,
            env_key_override,
        )
    )

    return {
        "provider_id": provider_id,
        "provider_name": provider_name,
        "base_url": base_url,
        "env_key": env_key,
        "wire_api": wire_api,
        "default_model": default_model,
        "default_effort": default_effort,
        "filter_main": filter_main,
        "reasoning_by_suffix": reasoning_by_suffix,
        "explicit_models_url": explicit_models_url,
        "models_urls": models_urls,
        "is_fireworks": is_fireworks,
        "has_env_provider_override": has_env_provider_override,
        "has_env_model": bool(env_model),
        "has_env_effort": bool(env_effort),
    }


def resolve_api_key(env: dict[str, str], env_key: str, allow_auth_json: bool = True) -> str:
    val = env.get(env_key, "").strip()
    if val:
        return val
    if allow_auth_json and AUTH_JSON_PATH.exists():
        try:
            auth = json.loads(AUTH_JSON_PATH.read_text(encoding="utf-8"))
            v = str(auth.get(env_key) or auth.get("OPENAI_API_KEY") or "").strip()
            if v:
                return v
        except Exception:
            pass
    return ""


def fetch_models(url: str, api_key: str) -> list[dict]:
    entries: list[dict] = []
    seen_ids: set[str] = set()
    next_url: str | None = url

    for _ in range(5):
        req = urllib.request.Request(
            next_url,
            headers={
                "Authorization": f"Bearer {api_key}",
                "Accept": "application/json",
                "User-Agent": "codex-t3-wrapper/1.0",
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
                display = str(item.get("displayName") or item.get("display_name") or "").strip() or slug
                seen_ids.add(slug)
                entries.append({"slug": slug, "display_name": display})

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
                display = str(item.get("displayName") or item.get("display_name") or "").strip() or slug
            else:
                continue
            if slug and slug not in seen_ids:
                seen_ids.add(slug)
                entries.append({"slug": slug, "display_name": display})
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


def choose_default_effort(available_efforts: list[str], preferred_effort: str) -> str:
    if preferred_effort in available_efforts:
        return preferred_effort
    for candidate in DEFAULT_EFFORT_FALLBACK_ORDER:
        if candidate in available_efforts:
            return candidate
    return available_efforts[0] if available_efforts else "none"


def build_catalog(
    main_entries: list[dict],
    variants_by_base: dict[str, set[str]],
    template: dict,
    provider_name: str,
    default_model: str,
    default_effort: str,
    reasoning_by_suffix: str = "auto",
) -> dict:
    ordered = sorted(
        main_entries,
        key=lambda e: (0 if e["slug"] == default_model else 1, e["display_name"].lower(), e["slug"].lower()),
    )
    base_levels = template.get("supported_reasoning_levels", [])
    any_suffix_models = any(bool(v) for v in variants_by_base.values())
    use_suffix_only = (
        reasoning_by_suffix in ("1", "true", "always", "strict")
        or (reasoning_by_suffix == "auto" and any_suffix_models)
    )
    models_out = []

    for idx, item in enumerate(ordered):
        slug = item["slug"]
        display_name = item.get("display_name") or slug
        entry = copy.deepcopy(template)
        entry["slug"] = slug
        entry["display_name"] = display_name
        entry["description"] = f"{provider_name} model ({slug})"
        entry["priority"] = idx
        entry["visibility"] = "list"
        entry["supported_in_api"] = True
        entry["prefer_websockets"] = False

        model_variants = variants_by_base.get(slug, set())
        if use_suffix_only:
            ordered_efforts = [eff for eff in EFFORT_SUFFIXES if eff in model_variants]
            if ordered_efforts:
                levels = [
                    {
                        "effort": eff,
                        "description": REASONING_DESCRIPTIONS.get(eff, f"{eff.capitalize()} reasoning"),
                    }
                    for eff in ordered_efforts
                ]
                entry["supported_reasoning_levels"] = levels
                entry["default_reasoning_level"] = choose_default_effort(ordered_efforts, default_effort)
            else:
                entry["supported_reasoning_levels"] = []
                entry["default_reasoning_level"] = "none"
        else:
            levels = copy.deepcopy(base_levels)
            existing_efforts = {lv.get("effort") for lv in levels}
            if "max" in model_variants and "max" not in existing_efforts:
                levels.append({"effort": "max", "description": "Maximum reasoning depth"})
            entry["supported_reasoning_levels"] = levels
            entry["default_reasoning_level"] = default_effort

        models_out.append(entry)

    return {"models": models_out}


def catalog_has_models(path: Path) -> bool:
    data = read_json_dict(path)
    models = data.get("models")
    return isinstance(models, list) and len(models) > 0


def is_cache_fresh(ttl: int, effective: dict) -> bool:
    if not catalog_has_models(CATALOG_PATH):
        return False
    try:
        age = time.time() - CATALOG_PATH.stat().st_mtime
    except OSError:
        return False
    if age >= ttl:
        return False
    meta = read_json_dict(META_PATH)
    if meta.get("schema_version") != SCHEMA_VERSION:
        return False
    return (
        meta.get("provider_id") == effective["provider_id"]
        and meta.get("base_url") == effective["base_url"]
        and meta.get("explicit_models_url", "") == effective["explicit_models_url"]
        and meta.get("default_model", "") == effective["default_model"]
        and meta.get("default_effort", "") == effective["default_effort"]
        and meta.get("filter_main", True) == effective["filter_main"]
        and meta.get("reasoning_by_suffix", "auto") == effective["reasoning_by_suffix"]
    )


def atomic_write_text(path: Path, content: str, mode: int = 0o644) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    fd, tmp_path = tempfile.mkstemp(prefix=f".{path.name}.", suffix=".tmp", dir=str(path.parent))
    try:
        with os.fdopen(fd, "w", encoding="utf-8") as f:
            f.write(content)
        os.chmod(tmp_path, mode)
        os.replace(tmp_path, path)
    finally:
        if os.path.exists(tmp_path):
            os.unlink(tmp_path)


def sync_models(force: bool = False, ttl: int = DEFAULT_TTL_SECONDS) -> tuple[bool, dict, dict, str]:
    cfg = parse_simple_toml(CONFIG_TOML)
    t3_settings = read_json_dict(T3_SETTINGS_PATH)
    env = resolve_runtime_env(t3_settings, DEFAULT_INSTANCE_ID)
    effective = resolve_effective_settings(cfg, env)

    api_key = resolve_api_key(env, effective["env_key"], allow_auth_json=not effective["is_fireworks"])
    if not force and is_cache_fresh(ttl, effective):
        return True, cfg, effective, api_key

    if not api_key:
        if force:
            print(f"Missing API key ({effective['env_key']}).", file=sys.stderr)
        return catalog_has_models(CATALOG_PATH), cfg, effective, api_key

    CODEX_HOME.mkdir(parents=True, exist_ok=True)
    lock_fp = None
    if fcntl is not None:
        try:
            lock_fp = open(LOCK_PATH, "w", encoding="utf-8")
            fcntl.flock(lock_fp.fileno(), fcntl.LOCK_EX)
        except OSError:
            lock_fp = None

    try:
        if not force and is_cache_fresh(ttl, effective):
            return True, cfg, effective, api_key

        entries: list[dict] = []
        used_url = ""
        last_exc: Exception | None = None
        for url in effective["models_urls"]:
            try:
                entries = fetch_models(url, api_key)
                if entries:
                    used_url = url
                    break
            except Exception as exc:
                last_exc = exc

        if not entries:
            if catalog_has_models(CATALOG_PATH):
                return True, cfg, effective, api_key
            if force and last_exc is not None:
                print(f"Failed to fetch models from {effective['models_urls'][0]}: {last_exc}", file=sys.stderr)
            return False, cfg, effective, api_key

        main_entries, variants_by_base = filter_main_models(entries, strip_variants=effective["filter_main"])
        if not main_entries:
            return catalog_has_models(CATALOG_PATH), cfg, effective, api_key

        template = json.loads(EMBEDDED_TEMPLATE_JSON)
        catalog = build_catalog(
            main_entries=main_entries,
            variants_by_base=variants_by_base,
            template=template,
            provider_name=effective["provider_name"],
            default_model=effective["default_model"],
            default_effort=effective["default_effort"],
            reasoning_by_suffix=effective["reasoning_by_suffix"],
        )
        rendered = json.dumps(catalog, indent=2) + "\n"

        if CATALOG_PATH.exists() and CATALOG_PATH.read_text(encoding="utf-8") == rendered:
            os.utime(CATALOG_PATH, None)
        else:
            atomic_write_text(CATALOG_PATH, rendered, mode=0o644)

        meta_payload = {
            "schema_version": SCHEMA_VERSION,
            "synced_at": int(time.time()),
            "provider_id": effective["provider_id"],
            "base_url": effective["base_url"],
            "explicit_models_url": effective["explicit_models_url"],
            "models_url": used_url,
            "default_model": effective["default_model"],
            "default_effort": effective["default_effort"],
            "filter_main": effective["filter_main"],
            "reasoning_by_suffix": effective["reasoning_by_suffix"],
        }
        atomic_write_text(META_PATH, json.dumps(meta_payload, indent=2) + "\n", mode=0o600)
        return True, cfg, effective, api_key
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


def find_real_codex() -> str:
    self_path = Path(__file__).resolve()
    override = os.environ.get("CODEX_REAL_BIN", "").strip()
    if override and os.path.isfile(override):
        return override

    candidates: list[Path] = []
    if os.name == "nt":
        appdata = os.environ.get("APPDATA", "")
        localappdata = os.environ.get("LOCALAPPDATA", "")
        candidates.extend([
            Path.home() / ".local" / "bin" / "codex.exe",
            Path(appdata) / "npm" / "codex.cmd" if appdata else Path(),
            Path(localappdata) / "Programs" / "codex" / "codex.exe" if localappdata else Path(),
        ])
        for name in ("codex.exe", "codex.cmd", "codex"):
            found = shutil.which(name)
            if found:
                candidates.append(Path(found))
    else:
        candidates.extend([
            Path.home() / ".local" / "bin" / "codex",
            Path("/opt/homebrew/bin/codex"),
            Path("/usr/local/bin/codex"),
            Path("/usr/bin/codex"),
        ])
        for directory in os.environ.get("PATH", "").split(os.pathsep):
            if directory:
                candidates.append(Path(directory) / "codex")

    for candidate in candidates:
        if not str(candidate) or not candidate.is_file():
            continue
        if os.name != "nt" and not os.access(candidate, os.X_OK):
            continue
        if is_same_file(candidate, self_path):
            continue
        if candidate.stem.lower().startswith("codex-t3-wrapper"):
            continue
        return str(candidate)

    raise FileNotFoundError("Could not locate real codex binary. Set CODEX_REAL_BIN to its full path.")


def has_config_override(args: list[str], key: str) -> bool:
    prefix = f"{key}="
    i = 0
    while i < len(args):
        arg = args[i]
        if arg in ("-c", "--config") and i + 1 < len(args):
            if args[i + 1].lstrip().startswith(prefix):
                return True
            i += 2
            continue
        if arg.startswith("-c") and arg[2:].lstrip().startswith(prefix):
            return True
        if arg.startswith("--config=") and arg[len("--config=") :].lstrip().startswith(prefix):
            return True
        i += 1
    return False


def append_config_override(injected: list[str], args: list[str], key: str, value: str) -> None:
    if not has_config_override(args, key):
        injected.extend(["-c", f"{key}={json.dumps(value)}"])


def main() -> int:
    args = sys.argv[1:]

    if args and args[0] == "--sync-models":
        parser = argparse.ArgumentParser(prog="codex-t3-wrapper --sync-models")
        parser.add_argument("--force", action="store_true")
        parser.add_argument("--ttl", type=int, default=DEFAULT_TTL_SECONDS)
        parsed = parser.parse_args(args[1:])
        ok, _, _, _ = sync_models(force=parsed.force, ttl=parsed.ttl)
        return 0 if ok else 1

    is_utility = bool(args) and args[0] in UTILITY_COMMANDS
    if not is_utility:
        cfg = parse_simple_toml(CONFIG_TOML)
        t3_settings = read_json_dict(T3_SETTINGS_PATH)
        env = resolve_runtime_env(t3_settings, DEFAULT_INSTANCE_ID)
        effective = resolve_effective_settings(cfg, env)
        api_key = resolve_api_key(env, effective["env_key"], allow_auth_json=not effective["is_fireworks"])

        should_sync = "app-server" in args or effective["has_env_provider_override"] or effective["has_env_model"]
        if should_sync:
            try:
                _, cfg, effective, api_key = sync_models(force=False)
            except Exception:
                pass

        if api_key and effective["env_key"] and not os.environ.get(effective["env_key"]):
            os.environ[effective["env_key"]] = api_key

        injected: list[str] = []
        if effective["has_env_provider_override"]:
            pid = effective["provider_id"]
            append_config_override(injected, args, "model_provider", pid)
            append_config_override(injected, args, f"model_providers.{pid}.name", effective["provider_name"])
            append_config_override(injected, args, f"model_providers.{pid}.base_url", effective["base_url"])
            append_config_override(injected, args, f"model_providers.{pid}.env_key", effective["env_key"])
            append_config_override(injected, args, f"model_providers.{pid}.wire_api", effective["wire_api"])

        if effective["has_env_model"] and effective["default_model"]:
            append_config_override(injected, args, "model", effective["default_model"])

        if effective["has_env_effort"] and effective["default_effort"]:
            append_config_override(injected, args, "model_reasoning_effort", effective["default_effort"])

        root = cfg.get("_root", {})
        has_catalog_cfg = bool(root.get("model_catalog_json"))
        if ("app-server" in args or effective["has_env_provider_override"]) and catalog_has_models(CATALOG_PATH):
            if effective["has_env_provider_override"] or not has_catalog_cfg:
                catalog_arg = str(CATALOG_PATH).replace("\\", "/")
                append_config_override(injected, args, "model_catalog_json", catalog_arg)

        if injected:
            args = [*injected, *args]

    real_codex = find_real_codex()
    if os.name == "nt":
        return subprocess.call([real_codex, *args])

    os.execv(real_codex, [real_codex, *args])
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
