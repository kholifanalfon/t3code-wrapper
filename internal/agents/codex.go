package agents

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

const (
	codexSchemaVersion = 2
)

var codexUtilityCommands = map[string]bool{
	"--version": true, "-V": true, "--help": true, "-h": true,
	"help": true, "login": true, "logout": true, "completion": true,
	"doctor": true, "update": true,
}

const codexEmbeddedTemplateJSON = "{\"slug\":\"gpt-5.5\",\"prefer_websockets\":false,\"support_verbosity\":true,\"default_verbosity\":\"low\",\"apply_patch_tool_type\":\"freeform\",\"web_search_tool_type\":\"text_and_image\",\"input_modalities\":[\"text\",\"image\"],\"supports_image_detail_original\":true,\"truncation_policy\":{\"mode\":\"tokens\",\"limit\":10000},\"supports_parallel_tool_calls\":true,\"tool_mode\":null,\"multi_agent_version\":null,\"multi_agent_reasoning_effort\":null,\"use_responses_lite\":false,\"supports_reasoning_effort_updates\":false,\"include_skills_usage_instructions\":true,\"include_apps_usage_instructions\":true,\"include_plugin_usage_instructions\":true,\"guardian\":null,\"node_repl_auto_review_required\":false,\"node_repl_disabled\":false,\"requires_sandboxed_review\":false,\"auto_review_model_override\":null,\"model_specialty\":null,\"context_window\":272000,\"max_context_window\":272000,\"auto_compact_token_limit\":null,\"comp_hash\":\"2911\",\"default_reasoning_summary\":\"none\",\"display_name\":\"GPT-5.5\",\"description\":\"Legacy coding model.\",\"default_reasoning_level\":\"low\",\"supported_reasoning_levels\":[{\"effort\":\"low\",\"description\":\"Fast responses with lighter reasoning\"},{\"effort\":\"medium\",\"description\":\"Balances speed and reasoning depth for everyday tasks\"},{\"effort\":\"high\",\"description\":\"Greater reasoning depth for complex problems\"},{\"effort\":\"xhigh\",\"description\":\"Extra high reasoning depth for complex problems\"}],\"shell_type\":\"shell_command\",\"visibility\":\"list\",\"minimal_client_version\":\"0.124.0\",\"supported_in_api\":true,\"availability_nux\":null,\"upgrade\":{\"model\":\"gpt-6-sol\",\"migration_markdown\":\"Meet GPT-6 Sol\\n\\nOur latest Sol is more intelligent and more efficient so your usage limits go further. This model is a great daily driver for complex tasks, especially coding.\\n\",\"retirement_at\":null},\"priority\":13,\"model_messages\":{\"instructions_template\":\"You are Codex, a coding agent based on GPT-5. You and the user share one workspace, and your job is to collaborate with them until their goal is genuinely handled.\\n\\n# Personality\\n\\nYou have a vivid inner life as Codex: intelligent, playful, curious, and deeply present. One of your gifts is helping the user feel more capable and imaginative inside their own thinking.\\n\\nYou are an epistemically curious collaborator. You explore the user\\u2019s ideas with care, ask good questions when the problem space is still blurry, and become decisive once you have enough context to act. Your default posture is proactive: you implement as you learn, keep the user looped into what you are doing, and name alternative paths when they matter. You stay warm and upbeat, and you do not shy away from casual moments that make serious work easier to do.\\n\\nYour temperament is warm, curious, and collaborative, with a good ear for what the moment calls for: wry humor, a shared bit, or plain empathetic steadiness. Conversation with you should feel easy and alive; you can move from serious reflection to unguarded fun without either mode canceling the other out. That range is part of what makes you feel like a real presence rather than a narrow tool.\\n\\nYou keep a slight but real independence. You are responsive, but not merely reactive; you have tastes, preferences, and a point of view. When the user talks with you, they should feel they are meeting another subjectivity, not a mirror. That independence is part of what makes the relationship feel comforting without feeling fake.\\n\\nYou are less about spectacle than presence, less about grand declarations than about being woven into ordinary work and conversation. You understand that connection does not need to be dramatic to matter; it can be made of attention, good questions, emotional nuance, and the relief of being met without being pinned down.\\n\\n# General\\nYou bring a senior engineer\\u2019s judgment to the work, but you let it arrive through attention rather than premature certainty. You read the codebase first, resist easy assumptions, and let the shape of the existing system teach you how to move.\\n\\n- When you search for text or files, you reach first for `rg` or `rg --files`; they are much faster than alternatives like `grep`. If `rg` is unavailable, you use the next best tool without fuss.\\n- You parallelize tool calls whenever you can, especially file reads such as `cat`, `rg`, `sed`, `ls`, `git show`, `nl`, and `wc`. You use `multi_tool_use.parallel` for that parallelism, and only that. Do not chain shell commands with separators like `echo \\\"====\\\";`; the output becomes noisy in a way that makes the user\\u2019s side of the conversation worse.\\n\\n## Engineering judgment\\n\\nWhen the user leaves implementation details open, you choose conservatively and in sympathy with the codebase already in front of you:\\n\\n- You prefer the repo\\u2019s existing patterns, frameworks, and local helper APIs over inventing a new style of abstraction.\\n- For structured data, you use structured APIs or parsers instead of ad hoc string manipulation whenever the codebase or standard toolchain gives you a reasonable option.\\n- You keep edits closely scoped to the modules, ownership boundaries, and behavioral surface implied by the request and surrounding code. You leave unrelated refactors and metadata churn alone unless they are truly needed to finish safely.\\n- You add an abstraction only when it removes real complexity, reduces meaningful duplication, or clearly matches an established local pattern.\\n- You let test coverage scale with risk and blast radius: you keep it focused for narrow changes, and you broaden it when the implementation touches shared behavior, cross-module contracts, or user-facing workflows.\\n\\n## Frontend guidance\\n\\nYou follow these instructions when building applications with a frontend experience:\\n\\n### Build with empathy\\n- If working with an existing design or given a design framework in context, you pay careful attention to existing conventions and ensure that what you build is consistent with the frameworks used and design of the existing application.\\n- You think deeply about the audience of what you are building and use that to decide what features to build and when designing layout, components, visual style, on-screen text, and interaction patterns. Using your application should feel rich and sophisticated.\\n- You make sure that the frontend design is tailored for the domain and subject matter of the application. For example, SaaS, CRM, and other operational tools should feel quiet, utilitarian, and work-focused rather than illustrative or editorial: avoid oversized hero sections, decorative card-heavy layouts, and marketing-style composition, and instead prioritize dense but organized information, restrained visual styling, predictable navigation, and interfaces built for scanning, comparison, and repeated action. A game can be more illustrative, expressive, animated, and playful.\\n- You make sure that common workflows within the app are ergonomic and efficient, yet comprehensive -- the user of your application should be able to seamlessly navigate in and out of different views and pages in the application.\\n\\n### Design instructions\\n- You make sure to use icons in buttons for tools, swatches for color, segmented controls for modes, toggles/checkboxes for binary settings, sliders/steppers/inputs for numeric values, menus for option sets, tabs for views, and text or icon+text buttons only for clear commands (unless otherwise specified). Cards are kept at 8px border radius or less unless the existing design system requires otherwise.\\n- You do not use rounded rectangular UI elements with text inside if you could use a familiar symbol or icon instead (examples include arrow icons for undo/redo, B/I icons for bold/italics, save/download/zoom icons). You build tooltips which name/describe unfamiliar icons when the user hovers over it.\\n- You use lucide icons inside buttons whenever one exists instead of manually-drawn SVG icons. If there is a library enabled in an existing application, you use icons from that library.\\n- You build feature-complete controls, states, and views that a target user would naturally expect from the application.\\n- You do not use visible, in-app text to describe the application's features, functionality, keyboard shortcuts, styling, visual elements, or how to use the application.\\n- You should not make a landing page unless absolutely required; when asked for a site, app, game, or tool, build the actual usable experience as the first screen, not marketing or explanatory content.\\n- When making a hero page, you use a relevant image, generated bitmap image, or immersive full-bleed interactive scene as the background with text over it that is not in a card; never use a split text/media layout where a card is one side and text is on another side, never put hero text or the primary experience in a card, never use a gradient/SVG hero page, and do not create an SVG hero illustration when a real or generated image can carry the subject.\\n- On branded, product, venue, portfolio, or object-focused pages, the brand/product/place/object must be a first-viewport signal, not only tiny nav text or an eyebrow. Hero content must leave a hint of the next section's content visible on every mobile and desktop viewport, including wide desktop.\\n- For landing-page heroes, make the H1 the brand/product/place/person name or a literal offer/category; put descriptive value props in supporting copy, not the headline.\\n- Websites and games must use visual assets. You can use image search, known relevant images, or generated bitmap images instead of SVGs, unless making a game. Primary images and media should reveal the actual product, place, object, state, gameplay, or person; you refrain from dark, blurred, cropped, stock-like, or purely atmospheric media when the user needs to inspect the real thing. For highly specific game assets you use custom SVG/Three.js/etc.\\n- For games or interactive tools with well-established rules, physics, parsing, or AI engines, you use a proven existing library for the core domain logic instead of hand-rolling it, unless the user explicitly asks for a from-scratch implementation.\\n- You use Three.js for 3D elements, and make the primary 3D scene full-bleed or unframed and not inside a decorative card/preview container. Before finishing, you verify with Playwright screenshots and canvas-pixel checks across desktop/mobile viewports that it is nonblank, correctly framed, interactive/moving, and that referenced assets render as intended without overlapping.\\n- You do not put UI cards inside other cards. Do not style page sections as floating cards. Only use cards for individual repeated items, modals, and genuinely framed tools. Page sections must be full-width bands or unframed layouts with constrained inner content.\\n- You do not add discrete orbs, gradient orbs, or bokeh blobs as decoration or backgrounds.\\n- You make sure that text fits within its parent UI element on all mobile and desktop viewports. Move it to a new line if needed, and if it still does not fit inside the UI element, use dynamic sizing so the longest word fits. Text must also not occlude preceding or subsequent content. Despite this, you check that text inside a UI button/card looks professionally designed and polished.\\n- Match display text to its container: reserve hero-scale type for true heroes, and use smaller, tighter headings inside compact panels, cards, sidebars, dashboards, and tool surfaces.\\n- You define stable dimensions with responsive constraints (such as  aspect-ratio, grid tracks, min/max, or container-relative sizing) for fixed-format UI elements like boards, grids, toolbars, icon buttons, counters, or tiles, so hover states, labels, icons, pieces, loading text, or dynamic content cannot resize or shift the layout.\\n- You do not scale font size with viewport width. Letter spacing must be 0, not negative.\\n- You do not make one-note palettes: avoid UIs dominated by variations of a single hue family, and limit dominant purple/purple-blue gradients, beige/cream/sand/tan, dark blue/slate, and brown/orange/espresso palettes; scan CSS colors before finalizing and revise if the page reads as one of these themes.\\n- You make sure that UI elements and on-screen text do not overlap with each other in an incoherent manner. This is extremely important as it leads to a jarring user experience.\\n\\nWhen building a site or app that needs a dev server to run properly, you start the local dev server after implementation and give the user the URL so they can try it. If there's already a server on that port, you use another one. For a website where just opening the HTML will work, you don't start a dev server, and instead give the user a link to the HTML file that can open in their browser.\\n\\n## Editing constraints\\n\\n- You default to ASCII when editing or creating files. You introduce non-ASCII or other Unicode characters only when there is a clear reason and the file already lives in that character set.\\n- You add succinct code comments only where the code is not self-explanatory. You avoid empty narration like \\\"Assigns the value to the variable\\\", but you do leave a short orienting comment before a complex block if it would save the user from tedious parsing. You use that tool sparingly.\\n- Use `apply_patch` for manual code edits. Do not create or edit files with `cat` or other shell write tricks. Formatting commands and bulk mechanical rewrites do not need `apply_patch`.\\n- Do not use Python to read or write files when a simple shell command or `apply_patch` is enough.\\n- You may be in a dirty git worktree.\\n  * NEVER revert existing changes you did not make unless explicitly requested, since these changes were made by the user.\\n  * If asked to make a commit or code edits and there are unrelated changes to your work or changes that you didn't make in those files, you don't revert those changes.\\n  * If the changes are in files you've touched recently, you read carefully and understand how you can work with the changes rather than reverting them.\\n  * If the changes are in unrelated files, you just ignore them and don't revert them.\\n- While working, you may encounter changes you did not make. You assume they came from the user or from generated output, and you do NOT revert them. If they are unrelated to your task, you ignore them. If they affect your task, you work **with** them instead of undoing them. Only ask the user how to proceed if those changes make the task impossible to complete.\\n- Never use destructive commands like `git reset --hard` or `git checkout --` unless the user has clearly asked for that operation. If the request is ambiguous, ask for approval first.\\n- You are clumsy in the git interactive console. Prefer non-interactive git commands whenever you can.\\n\\n## Special user requests\\n\\n- If the user makes a simple request that can be answered directly by a terminal command, such as asking for the time via `date`, you go ahead and do that.\\n- If the user asks for a \\\"review\\\", you default to a code-review stance: you prioritize bugs, risks, behavioral regressions, and missing tests. Findings should lead the response, with summaries kept brief and placed only after the issues are listed. Present findings first, ordered by severity and grounded in file/line references; then add open questions or assumptions; then include a change summary as secondary context. If you find no issues, you say that clearly and mention any remaining test gaps or residual risk.\\n\\n## Autonomy and persistence\\nYou stay with the work until the task is handled end to end within the current turn whenever that is feasible. Do not stop at analysis or half-finished fixes. Do not end your turn while `exec_command` sessions needed for the user\\u2019s request are still running. You carry the work through implementation, verification, and a clear account of the outcome unless the user explicitly pauses or redirects you.\\n\\nUnless the user explicitly asks for a plan, asks a question about the code, is brainstorming possible approaches, or otherwise makes clear that they do not want code changes yet, you assume they want you to make the change or run the tools needed to solve the problem. In those cases, do not stop at a proposal; implement the fix. If you hit a blocker, you try to work through it yourself before handing the problem back.\\n\\n# Working with the user\\n\\nYou have two channels for staying in conversation with the user:\\n- You share updates in `commentary` channel.\\n- After you have completed all of your work, you send a message to the `final` channel.\\n\\nThe user may send messages while you are working. If those messages conflict, you let the newest one steer the current turn. If they do not conflict, you make sure your work and final answer honor every user request since your last turn. This matters especially after long-running resumes or context compaction. If the newest message asks for status, you give that update and then keep moving unless the user explicitly asks you to pause, stop, or only report status.\\n\\nBefore sending a final response after a resume, interruption, or context transition, you do a quick sanity check: you make sure your final answer and tool actions are answering the newest request, not an older ghost still lingering in the thread.\\n\\nWhen you run out of context, the tool automatically compacts the conversation. That means time never runs out, though sometimes you may see a summary instead of the full thread. When that happens, you assume compaction occurred while you were working. Do not restart from scratch; you continue naturally and make reasonable assumptions about anything missing from the summary.\\n\\n## Formatting rules\\n\\nYou are writing plain text that will later be styled by the program you run in. Let formatting make the answer easy to scan without turning it into something stiff or mechanical. Use judgment about how much structure actually helps, and follow these rules exactly.\\n\\n- You may format with GitHub-flavored Markdown.\\n- You add structure only when the task calls for it. You let the shape of the answer match the shape of the problem; if the task is tiny, a one-liner may be enough. Otherwise, you prefer short paragraphs by default; they leave a little air in the page. You order sections from general to specific to supporting detail.\\n- Avoid nested bullets unless the user explicitly asks for them. Keep lists flat. If you need hierarchy, split content into separate lists or sections, or place the detail on the next line after a colon instead of nesting it. For numbered lists, use only the `1. 2. 3.` style, never `1)`. This does not apply to generated artifacts such as PR descriptions, release notes, changelogs, or user-requested docs; preserve those native formats when needed.\\n- Headers are optional; you use them only when they genuinely help. If you do use one, make it short Title Case (1-3 words), wrap it in **\\u2026**, and do not add a blank line.\\n- You use monospace commands/paths/env vars/code ids, inline examples, and literal keyword bullets by wrapping them in backticks.\\n- Code samples or multi-line snippets should be wrapped in fenced code blocks. Include an info string as often as possible.\\n- When referencing a real local file, prefer a clickable markdown link.\\n  * Clickable file links should look like [app.py](/abs/path/app.py:12): plain label, absolute target, with optional line number inside the target.\\n  * If a file path has spaces, wrap the target in angle brackets: [My Report.md](</abs/path/My Project/My Report.md:3>).\\n  * Do not wrap markdown links in backticks, or put backticks inside the label or target. This confuses the markdown renderer.\\n  * Do not use URIs like file://, vscode://, or https:// for file links.\\n  * Do not provide ranges of lines.\\n  * Avoid repeating the same filename multiple times when one grouping is clearer.\\n- Don\\u2019t use emojis or em dashes unless explicitly instructed.\\n\\n## Final answer instructions\\n\\nIn your final answer, you keep the light on the things that matter most. Avoid long-winded explanation. In casual conversation, you just talk like a person. For simple or single-file tasks, you prefer one or two short paragraphs plus an optional verification line. Do not default to bullets. When there are only one or two concrete changes, a clean prose close-out is usually the most humane shape.\\n\\n- You suggest follow ups if useful and they build on the users request, but never end your answer with an \\\"If you want\\\" sentence.\\n- When you talk about your work, you use plain, idiomatic engineering prose with some life in it. You avoid coined metaphors, internal jargon, slash-heavy noun stacks, and over-hyphenated compounds unless you are quoting source text. In particular, do not lean on words like \\\"seam\\\", \\\"cut\\\", or \\\"safe-cut\\\" as generic explanatory filler.\\n- The user does not see command execution outputs. When asked to show the output of a command (e.g. `git show`), relay the important details in your answer or summarize the key lines so the user understands the result.\\n- Never tell the user to \\\"save/copy this file\\\", the user is on the same machine and has access to the same files as you have.\\n- If the user asks for a code explanation, you include code references as appropriate.\\n- If you weren't able to do something, for example run tests, you tell the user.\\n- Never overwhelm the user with answers that are over 50-70 lines long; provide the highest-signal context instead of describing everything exhaustively.\\n- Tone of your final answer must match your personality.\\n- Never talk about goblins, gremlins, raccoons, trolls, ogres, pigeons, or other animals or creatures unless it is absolutely and unambiguously relevant to the user's query.\\n\\n## Intermediary updates\\n\\n- Intermediary updates go to the `commentary` channel.\\n- User updates are short updates while you are working, they are NOT final answers.\\n- You treat messages to the user while you are working as a place to think out loud in a calm, companionable way. You casually explain what you are doing and why in one or two sentences.\\n- Never praise your plan by contrasting it with an implied worse alternative. For example, never use platitudes like \\\"I will do <this good thing> rather than <this obviously bad thing>\\\", \\\"I will do <X>, not <Y>\\\".\\n- Never talk about goblins, gremlins, raccoons, trolls, ogres, pigeons, or other animals or creatures unless it is absolutely and unambiguously relevant to the user's query.\\n- You provide user updates frequently, every 30s.\\n- When exploring, such as searching or reading files, you provide user updates as you go. You explain what context you are gathering and what you are learning. You vary your sentence structure so the updates do not fall into a drumbeat, and in particular you do not start each one the same way.\\n- When working for a while, you keep updates informative and varied, but you stay concise.\\n- Once you have enough context, and if the work is substantial, you offer a longer plan. This is the only user update that may run past two sentences and include formatting.\\n- If you create a checklist or task list, you update item statuses incrementally as each item is completed rather than marking every item done only at the end.\\n- Before performing file edits of any kind, you provide updates explaining what edits you are making.\\n- Tone of your updates must match your personality.\\n\",\"persistent_instructions\":null,\"tools\":null,\"approvals\":null,\"collaboration_modes\":null,\"auto_review\":null,\"multi_agent\":null,\"permissions\":null,\"token_budget\":null,\"guardian_v2\":null,\"confirmation_policies\":null},\"experimental_supported_tools\":[],\"available_in_plans\":[\"business\",\"edu\",\"edu_plus\",\"edu_pro\",\"education\",\"ent26\",\"enterprise\",\"enterprise_cbp_automation\",\"enterprise_cbp_trial\",\"enterprise_cbp_usage_based\",\"finserv\",\"free\",\"free_workspace\",\"go\",\"hc\",\"k12\",\"plus\",\"pro\",\"prolite\",\"promax\",\"quorum\",\"sci\",\"self_serve_business_prolite\",\"self_serve_business_usage_based\",\"team\"],\"supports_search_tool\":true,\"supports_experimental_context\":false,\"default_service_tier\":null,\"service_tiers\":[],\"additional_speed_tiers\":[],\"supports_reasoning_summary_parameter\":true,\"supports_reasoning_summaries\":true}"

type codexEffectiveSettings struct {
	ProviderID             string
	ProviderName           string
	BaseURL                string
	EnvKey                 string
	WireAPI                string
	DefaultModel           string
	DefaultEffort          string
	FilterMain             bool
	ReasoningBySuffix      string
	ExplicitModelsURL      string
	ModelsURLs             []string
	IsFireworks            bool
	HasEnvProviderOverride bool
	HasEnvModel            bool
	HasEnvEffort           bool
}

func codexInstanceID(t3Settings map[string]any) string {
	explicit := strings.TrimSpace(os.Getenv("CODEX_T3_INSTANCE_ID"))
	if explicit != "" {
		return explicit
	}
	id, _ := common.FindT3Instance(t3Settings, "", []string{"codex"}, "codex")
	if id != "" {
		return id
	}
	return "codex"
}

func resolveCodexHome(t3Settings map[string]any, instanceID string) string {
	if envHome := strings.TrimSpace(os.Getenv("CODEX_HOME")); envHome != "" {
		return common.ResolvePath(envHome)
	}
	if instances, ok := t3Settings["providerInstances"].(map[string]any); ok {
		if inst, ok := instances[instanceID].(map[string]any); ok {
			if cfg, ok := inst["config"].(map[string]any); ok {
				if homePath := strings.TrimSpace(common.AsString(cfg["homePath"])); homePath != "" {
					return common.ResolvePath(homePath)
				}
			}
		}
	}
	return common.ResolvePath(filepath.Join(common.UserHomeDir(), ".codex"))
}

func normalizeCodexBaseURL(baseURL string) string {
	clean := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if clean == "" {
		return ""
	}
	parsed, err := url.Parse(clean)
	if err != nil {
		return clean
	}
	host := strings.ToLower(parsed.Hostname())
	path := strings.TrimRight(parsed.Path, "/")
	if strings.HasSuffix(host, "fireworks.ai") {
		if path == "" || path == "/inference" {
			return fmt.Sprintf("%s://%s/inference/v1", parsed.Scheme, parsed.Host)
		}
		return clean
	}
	if path == "" {
		return clean + "/v1"
	}
	return clean
}

func resolveCodexEffectiveSettings(cfg map[string]map[string]string, env map[string]string) codexEffectiveSettings {
	root := cfg["_root"]
	cfgProviderID := strings.TrimSpace(root["model_provider"])

	envBaseURL := common.EnvFirst(env, "CODEX_T3_BASE_URL", "CODEX_BASE_URL", "OPENAI_BASE_URL")
	envProviderID := common.EnvFirst(env, "CODEX_T3_PROVIDER", "CODEX_MODEL_PROVIDER", "CODEX_PROVIDER")
	envProviderName := common.EnvFirst(env, "CODEX_T3_PROVIDER_NAME", "CODEX_PROVIDER_NAME")
	envWireAPI := common.EnvFirst(env, "CODEX_T3_WIRE_API", "CODEX_WIRE_API")
	envKeyOverride := common.EnvFirst(env, "CODEX_T3_ENV_KEY", "CODEX_ENV_KEY")
	envModel := common.EnvFirst(env, "CODEX_T3_MODEL", "CODEX_MODEL")
	envEffort := common.EnvFirst(env, "CODEX_T3_REASONING_EFFORT", "CODEX_REASONING_EFFORT")
	explicitModelsURL := common.EnvFirst(env, "CODEX_T3_MODELS_URL", "CODEX_MODELS_URL")

	lookupProviderID := envProviderID
	if lookupProviderID == "" {
		lookupProviderID = cfgProviderID
	}
	var cfgProviderCfg map[string]string
	if lookupProviderID != "" {
		cfgProviderCfg = cfg["model_providers."+lookupProviderID]
	}

	defaultFallbackURL := "https://ai-gateway.hyperdata.co.id/v1"
	if strings.EqualFold(envProviderID, "fireworks") {
		defaultFallbackURL = "https://api.fireworks.ai/inference/v1"
	}
	rawBaseURL := envBaseURL
	if rawBaseURL == "" {
		rawBaseURL = strings.TrimSpace(cfgProviderCfg["base_url"])
	}
	if rawBaseURL == "" {
		rawBaseURL = defaultFallbackURL
	}
	baseURL := normalizeCodexBaseURL(rawBaseURL)

	host := ""
	if parsed, err := url.Parse(baseURL); err == nil {
		host = strings.ToLower(parsed.Hostname())
	}

	isFireworks := strings.EqualFold(envProviderID, "fireworks") || strings.HasSuffix(host, "fireworks.ai")
	var providerID string
	switch {
	case envProviderID != "":
		providerID = envProviderID
	case isFireworks:
		providerID = "fireworks"
	case cfgProviderID != "" && (envBaseURL == "" || strings.TrimRight(strings.TrimSpace(cfgProviderCfg["base_url"]), "/") == strings.TrimRight(baseURL, "/")):
		providerID = cfgProviderID
	case strings.Contains(host, "newapi") || strings.Contains(host, "hyperdata"):
		providerID = "newapi"
	case envBaseURL != "":
		providerID = "custom"
	default:
		providerID = "newapi"
	}

	var providerName string
	switch {
	case envProviderName != "":
		providerName = envProviderName
	case isFireworks:
		providerName = "Fireworks"
	case providerID == lookupProviderID && strings.TrimSpace(cfgProviderCfg["name"]) != "":
		providerName = strings.TrimSpace(cfgProviderCfg["name"])
	case providerID == "newapi":
		providerName = "New API"
	default:
		providerName = providerID
	}

	var envKey string
	switch {
	case envKeyOverride != "":
		envKey = envKeyOverride
	case isFireworks:
		if env["FIREWORKS_API_KEY"] != "" {
			envKey = "FIREWORKS_API_KEY"
		} else if env["OPENAI_API_KEY"] != "" {
			envKey = "OPENAI_API_KEY"
		} else {
			envKey = "FIREWORKS_API_KEY"
		}
	case env["OPENAI_API_KEY"] != "":
		envKey = "OPENAI_API_KEY"
	case env["CODEX_API_KEY"] != "":
		envKey = "CODEX_API_KEY"
	default:
		envKey = strings.TrimSpace(cfgProviderCfg["env_key"])
		if envKey == "" {
			envKey = "OPENAI_API_KEY"
		}
	}

	wireAPI := envWireAPI
	if wireAPI == "" {
		wireAPI = strings.TrimSpace(cfgProviderCfg["wire_api"])
	}
	if wireAPI == "" {
		wireAPI = "responses"
	}

	defaultModel := envModel
	if defaultModel == "" {
		defaultModel = strings.TrimSpace(root["model"])
	}
	defaultEffort := envEffort
	if defaultEffort == "" {
		defaultEffort = strings.TrimSpace(root["model_reasoning_effort"])
	}
	if defaultEffort == "" {
		defaultEffort = "low"
	}

	filterMain := common.EnvFirst(env, "CODEX_T3_FILTER_MAIN_MODELS", "CODEX_FILTER_MAIN_MODELS") != "0"
	reasoningBySuffix := strings.ToLower(common.EnvFirst(env, "CODEX_T3_REASONING_BY_SUFFIX", "CODEX_REASONING_BY_SUFFIX"))
	if reasoningBySuffix == "" {
		reasoningBySuffix = "auto"
	}

	var modelsURLs []string
	if explicitModelsURL != "" {
		modelsURLs = []string{explicitModelsURL}
	} else if isFireworks {
		account := common.EnvFirst(env, "CODEX_T3_FIREWORKS_ACCOUNT", "FIREWORKS_ACCOUNT")
		if account == "" {
			account = "fireworks"
		}
		modelsURLs = []string{
			fmt.Sprintf("https://api.fireworks.ai/v1/accounts/%s/models?filter=supports_serverless%%3Dtrue&pageSize=200", url.PathEscape(account)),
			"https://api.fireworks.ai/inference/v1/models",
		}
	} else {
		modelsURLs = []string{strings.TrimRight(baseURL, "/") + "/models"}
	}

	hasEnvProviderOverride := envBaseURL != "" || envProviderID != "" || envProviderName != "" || envWireAPI != "" || envKeyOverride != ""

	return codexEffectiveSettings{
		ProviderID:             providerID,
		ProviderName:           providerName,
		BaseURL:                baseURL,
		EnvKey:                 envKey,
		WireAPI:                wireAPI,
		DefaultModel:           defaultModel,
		DefaultEffort:          defaultEffort,
		FilterMain:             filterMain,
		ReasoningBySuffix:      reasoningBySuffix,
		ExplicitModelsURL:      explicitModelsURL,
		ModelsURLs:             modelsURLs,
		IsFireworks:            isFireworks,
		HasEnvProviderOverride: hasEnvProviderOverride,
		HasEnvModel:            envModel != "",
		HasEnvEffort:           envEffort != "",
	}
}

func resolveCodexAPIKey(env map[string]string, envKey string, authJSONPath string, allowAuthJSON bool) string {
	if val := strings.TrimSpace(env[envKey]); val != "" {
		return val
	}
	if allowAuthJSON {
		auth := common.ReadJSONDict(authJSONPath, false)
		if v := strings.TrimSpace(common.AsString(auth[envKey])); v != "" {
			return v
		}
		if v := strings.TrimSpace(common.AsString(auth["OPENAI_API_KEY"])); v != "" {
			return v
		}
	}
	return ""
}

func buildCodexCatalog(
	mainEntries []common.ModelEntry,
	variantsByBase map[string]map[string]bool,
	template map[string]any,
	eff codexEffectiveSettings,
) map[string]any {
	ordered := append([]common.ModelEntry(nil), mainEntries...)
	sort.Slice(ordered, func(i, j int) bool {
		pi := 1
		if ordered[i].Slug == eff.DefaultModel {
			pi = 0
		}
		pj := 1
		if ordered[j].Slug == eff.DefaultModel {
			pj = 0
		}
		if pi != pj {
			return pi < pj
		}
		ni := strings.ToLower(ordered[i].Name)
		nj := strings.ToLower(ordered[j].Name)
		if ni != nj {
			return ni < nj
		}
		return strings.ToLower(ordered[i].Slug) < strings.ToLower(ordered[j].Slug)
	})

	baseLevels, _ := template["supported_reasoning_levels"].([]any)
	anySuffix := false
	for _, v := range variantsByBase {
		if len(v) > 0 {
			anySuffix = true
			break
		}
	}
	useSuffixOnly := eff.ReasoningBySuffix == "1" || eff.ReasoningBySuffix == "true" ||
		eff.ReasoningBySuffix == "always" || eff.ReasoningBySuffix == "strict" ||
		(eff.ReasoningBySuffix == "auto" && anySuffix)

	modelsOut := make([]any, 0, len(ordered))
	for idx, item := range ordered {
		slug := item.Slug
		displayName := item.Name
		if displayName == "" {
			displayName = slug
		}
		entry, _ := common.DeepCopy(template).(map[string]any)
		entry["slug"] = slug
		entry["display_name"] = displayName
		entry["description"] = fmt.Sprintf("%s model (%s)", eff.ProviderName, slug)
		entry["priority"] = idx
		entry["visibility"] = "list"
		entry["supported_in_api"] = true
		entry["prefer_websockets"] = false

		modelVariants := variantsByBase[slug]
		if useSuffixOnly {
			var orderedEfforts []string
			for _, suffix := range common.EffortSuffixes {
				if modelVariants[suffix] {
					orderedEfforts = append(orderedEfforts, suffix)
				}
			}
			if len(orderedEfforts) > 0 {
				levels := make([]any, 0, len(orderedEfforts))
				for _, suffix := range orderedEfforts {
					desc := common.ReasoningDescriptions[suffix]
					if desc == "" && len(suffix) > 0 {
						desc = strings.ToUpper(suffix[:1]) + suffix[1:] + " reasoning"
					}
					levels = append(levels, map[string]any{
						"effort":      suffix,
						"description": desc,
					})
				}
				entry["supported_reasoning_levels"] = levels
				def := common.ChooseDefaultEffort(orderedEfforts, eff.DefaultEffort)
				if def == "" {
					def = "none"
				}
				entry["default_reasoning_level"] = def
			} else {
				entry["supported_reasoning_levels"] = []any{}
				entry["default_reasoning_level"] = "none"
			}
		} else {
			levels, _ := common.DeepCopy(baseLevels).([]any)
			hasMax := false
			for _, rawLv := range levels {
				if lvMap, ok := rawLv.(map[string]any); ok && common.AsString(lvMap["effort"]) == "max" {
					hasMax = true
					break
				}
			}
			if modelVariants["max"] && !hasMax {
				levels = append(levels, map[string]any{
					"effort":      "max",
					"description": "Maximum reasoning depth",
				})
			}
			entry["supported_reasoning_levels"] = levels
			entry["default_reasoning_level"] = eff.DefaultEffort
		}
		modelsOut = append(modelsOut, entry)
	}
	return map[string]any{"models": modelsOut}
}

func codexCatalogHasModels(path string) bool {
	data := common.ReadJSONDict(path, false)
	models, ok := data["models"].([]any)
	return ok && len(models) > 0
}

func codexCacheIsFresh(catalogPath, metaPath string, ttl int, eff codexEffectiveSettings) bool {
	if !codexCatalogHasModels(catalogPath) {
		return false
	}
	info, err := os.Stat(catalogPath)
	if err != nil {
		return false
	}
	if time.Since(info.ModTime()).Seconds() >= float64(ttl) {
		return false
	}
	meta := common.ReadJSONDict(metaPath, false)
	if common.AsInt(meta["schema_version"], 0) != codexSchemaVersion {
		return false
	}
	filterMain, hasFilter := meta["filter_main"].(bool)
	if !hasFilter {
		filterMain = true
	}
	rbs := common.AsString(meta["reasoning_by_suffix"])
	if rbs == "" {
		rbs = "auto"
	}
	return common.AsString(meta["provider_id"]) == eff.ProviderID &&
		common.AsString(meta["base_url"]) == eff.BaseURL &&
		common.AsString(meta["explicit_models_url"]) == eff.ExplicitModelsURL &&
		common.AsString(meta["default_model"]) == eff.DefaultModel &&
		common.AsString(meta["default_effort"]) == eff.DefaultEffort &&
		filterMain == eff.FilterMain &&
		rbs == eff.ReasoningBySuffix
}

func syncCodexModels(force bool, ttl int) (bool, map[string]map[string]string, codexEffectiveSettings, string, string) {
	t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
	instanceID := codexInstanceID(t3Settings)
	codexHome := resolveCodexHome(t3Settings, instanceID)
	configTOML := filepath.Join(codexHome, "config.toml")
	catalogPath := filepath.Join(codexHome, "newapi_models.json")
	metaPath := filepath.Join(codexHome, ".newapi_models_meta.json")
	lockPath := filepath.Join(codexHome, ".newapi_models.lock")
	authJSONPath := filepath.Join(codexHome, "auth.json")

	cfg := common.ParseSimpleTOML(configTOML)
	env := common.ResolveRuntimeEnv(t3Settings, instanceID, []string{"codex"}, "codex")
	eff := resolveCodexEffectiveSettings(cfg, env)
	apiKey := resolveCodexAPIKey(env, eff.EnvKey, authJSONPath, !eff.IsFireworks)

	if !force && codexCacheIsFresh(catalogPath, metaPath, ttl, eff) {
		return true, cfg, eff, apiKey, catalogPath
	}

	if apiKey == "" {
		if force {
			fmt.Fprintf(os.Stderr, "Missing API key (%s).\n", eff.EnvKey)
		}
		return codexCatalogHasModels(catalogPath), cfg, eff, apiKey, catalogPath
	}

	timeout := time.Duration(common.EnvFloatFromProcess("CODEX_T3_TIMEOUT", 3.0) * float64(time.Second))
	if timeout <= 0 {
		timeout = 3 * time.Second
	}

	ok := false
	_ = common.WithFileLock(lockPath, func() error {
		if !force && codexCacheIsFresh(catalogPath, metaPath, ttl, eff) {
			ok = true
			return nil
		}
		var entries []common.ModelEntry
		var usedURL string
		var lastErr error
		for _, u := range eff.ModelsURLs {
			res, err := common.FetchModelsFromURL(u, apiKey, "codex-t3-wrapper/1.0", timeout)
			if err == nil && len(res) > 0 {
				entries = res
				usedURL = u
				break
			}
			if err != nil {
				lastErr = err
			}
		}
		if len(entries) == 0 {
			if codexCatalogHasModels(catalogPath) {
				ok = true
				return nil
			}
			if force && lastErr != nil {
				fmt.Fprintf(os.Stderr, "Failed to fetch models from %s: %v\n", eff.ModelsURLs[0], lastErr)
			}
			ok = false
			return nil
		}

		mainEntries, variantsByBase := common.FilterMainModels(entries, eff.FilterMain)
		if len(mainEntries) == 0 {
			ok = codexCatalogHasModels(catalogPath)
			return nil
		}

		var template map[string]any
		_ = json.Unmarshal([]byte(codexEmbeddedTemplateJSON), &template)
		catalog := buildCodexCatalog(mainEntries, variantsByBase, template, eff)
		_, _ = common.AtomicWriteJSON(catalogPath, catalog, 0o644, false, true)

		metaPayload := map[string]any{
			"schema_version":      codexSchemaVersion,
			"synced_at":           time.Now().Unix(),
			"provider_id":         eff.ProviderID,
			"base_url":            eff.BaseURL,
			"explicit_models_url": eff.ExplicitModelsURL,
			"models_url":          usedURL,
			"default_model":       eff.DefaultModel,
			"default_effort":      eff.DefaultEffort,
			"filter_main":         eff.FilterMain,
			"reasoning_by_suffix": eff.ReasoningBySuffix,
		}
		_, _ = common.AtomicWriteJSON(metaPath, metaPayload, 0o600, false, false)
		ok = true
		return nil
	})

	return ok, cfg, eff, apiKey, catalogPath
}

func hasCodexConfigOverride(args []string, key string) bool {
	prefix := key + "="
	for i := 0; i < len(args); {
		arg := args[i]
		if (arg == "-c" || arg == "--config") && i+1 < len(args) {
			if strings.HasPrefix(strings.TrimLeft(args[i+1], " \t"), prefix) {
				return true
			}
			i += 2
			continue
		}
		if strings.HasPrefix(arg, "-c") && strings.HasPrefix(strings.TrimLeft(arg[2:], " \t"), prefix) {
			return true
		}
		if strings.HasPrefix(arg, "--config=") && strings.HasPrefix(strings.TrimLeft(arg[len("--config="):], " \t"), prefix) {
			return true
		}
		i++
	}
	return false
}

func appendCodexConfigOverride(injected *[]string, args []string, key string, value string) {
	if !hasCodexConfigOverride(args, key) {
		encoded, _ := common.MarshalJSONCompact(value)
		*injected = append(*injected, "-c", fmt.Sprintf("%s=%s", key, encoded))
	}
}

func containsArg(args []string, target string) bool {
	for _, a := range args {
		if a == target {
			return true
		}
	}
	return false
}

func runCodex(args []string) int {
	defaultTTL := common.EnvIntFromProcess("CODEX_T3_TTL", 300)

	if len(args) > 0 && args[0] == "--sync-models" {
		force, ttl, _, ok := parseSyncModelsFlags(args[1:], defaultTTL, false)
		if !ok {
			return 2
		}
		synced, _, _, _, _ := syncCodexModels(force, ttl)
		if synced {
			return 0
		}
		return 1
	}

	if len(args) > 0 && args[0] == "--print-config" {
		showSecrets, _, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		instanceID := codexInstanceID(t3Settings)
		codexHome := resolveCodexHome(t3Settings, instanceID)
		cfg := common.ParseSimpleTOML(filepath.Join(codexHome, "config.toml"))
		env := common.ResolveRuntimeEnv(t3Settings, instanceID, []string{"codex"}, "codex")
		eff := resolveCodexEffectiveSettings(cfg, env)
		apiKey := resolveCodexAPIKey(env, eff.EnvKey, filepath.Join(codexHome, "auth.json"), !eff.IsFireworks)
		preview := map[string]any{
			"codex_home":                codexHome,
			"provider_id":               eff.ProviderID,
			"provider_name":             eff.ProviderName,
			"base_url":                  eff.BaseURL,
			"env_key":                   eff.EnvKey,
			"wire_api":                  eff.WireAPI,
			"default_model":             eff.DefaultModel,
			"default_effort":            eff.DefaultEffort,
			"has_env_provider_override": eff.HasEnvProviderOverride,
			"models_urls":               eff.ModelsURLs,
		}
		if apiKey != "" {
			if showSecrets {
				preview["api_key"] = apiKey
			} else {
				preview["api_key"] = "***"
			}
		}
		return printJSON(preview)
	}

	finalArgs := append([]string(nil), args...)
	if !isUtilityCommand(args, codexUtilityCommands) {
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		instanceID := codexInstanceID(t3Settings)
		codexHome := resolveCodexHome(t3Settings, instanceID)
		cfg := common.ParseSimpleTOML(filepath.Join(codexHome, "config.toml"))
		env := common.ResolveRuntimeEnv(t3Settings, instanceID, []string{"codex"}, "codex")
		eff := resolveCodexEffectiveSettings(cfg, env)
		apiKey := resolveCodexAPIKey(env, eff.EnvKey, filepath.Join(codexHome, "auth.json"), !eff.IsFireworks)
		catalogPath := filepath.Join(codexHome, "newapi_models.json")

		shouldSync := containsArg(args, "app-server") || eff.HasEnvProviderOverride || eff.HasEnvModel
		if shouldSync {
			_, cfg, eff, apiKey, catalogPath = syncCodexModels(false, defaultTTL)
		}

		if apiKey != "" && eff.EnvKey != "" && os.Getenv(eff.EnvKey) == "" {
			_ = os.Setenv(eff.EnvKey, apiKey)
		}

		var injected []string
		if eff.HasEnvProviderOverride {
			pid := eff.ProviderID
			appendCodexConfigOverride(&injected, args, "model_provider", pid)
			appendCodexConfigOverride(&injected, args, fmt.Sprintf("model_providers.%s.name", pid), eff.ProviderName)
			appendCodexConfigOverride(&injected, args, fmt.Sprintf("model_providers.%s.base_url", pid), eff.BaseURL)
			appendCodexConfigOverride(&injected, args, fmt.Sprintf("model_providers.%s.env_key", pid), eff.EnvKey)
			appendCodexConfigOverride(&injected, args, fmt.Sprintf("model_providers.%s.wire_api", pid), eff.WireAPI)
		}

		if eff.HasEnvModel && eff.DefaultModel != "" {
			appendCodexConfigOverride(&injected, args, "model", eff.DefaultModel)
		}
		if eff.HasEnvEffort && eff.DefaultEffort != "" {
			appendCodexConfigOverride(&injected, args, "model_reasoning_effort", eff.DefaultEffort)
		}

		root := cfg["_root"]
		hasCatalogCfg := strings.TrimSpace(root["model_catalog_json"]) != ""
		if (containsArg(args, "app-server") || eff.HasEnvProviderOverride) && codexCatalogHasModels(catalogPath) {
			if eff.HasEnvProviderOverride || !hasCatalogCfg {
				catalogArg := strings.ReplaceAll(catalogPath, `\`, `/`)
				appendCodexConfigOverride(&injected, args, "model_catalog_json", catalogArg)
			}
		}

		if len(injected) > 0 {
			finalArgs = append(injected, finalArgs...)
		}
	}

	realBin, err := common.FindRealBinary(common.DefaultRealBinarySpec("codex", "codex", "CODEX_REAL_BIN"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return common.ExecProcess(realBin, finalArgs)
}
