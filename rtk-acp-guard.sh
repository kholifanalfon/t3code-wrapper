#!/usr/bin/env bash
set -u

export PATH="/usr/local/bin:/opt/homebrew/bin:/usr/bin:/bin:${PATH:-}"

JQ_BIN=$(command -v jq 2>/dev/null || true)
[[ -x "$JQ_BIN" ]] || JQ_BIN="/usr/local/bin/jq"
[[ -x "$JQ_BIN" ]] || JQ_BIN="/usr/bin/jq"

RTK_BIN=$(command -v rtk 2>/dev/null || true)
[[ -x "$RTK_BIN" ]] || RTK_BIN="/usr/local/bin/rtk"
[[ -x "$RTK_BIN" ]] || RTK_BIN="/opt/homebrew/bin/rtk"

allow() {
  printf '{"decision":"allow"}\n'
  exit 0
}

if [[ ! -x "$JQ_BIN" || ! -x "$RTK_BIN" ]]; then
  allow
fi

CMD=$("$JQ_BIN" -r '.toolCall.args.CommandLine // .tool_input.CommandLine // ""' 2>/dev/null || true)
CMD="${CMD#"${CMD%%[![:space:]]*}"}"
CMD="${CMD%"${CMD##*[![:space:]]}"}"

# Loloskan instan jika kosong
if [[ -z "$CMD" ]]; then
  allow
fi

# Prefix awal segmen perintah (awal baris atau setelah &&, ||, ; serta env/time/command/VAR=val)
SEG_PREFIX='(^|(&&|\|\||;)[[:space:]]*)((env|time|command|[[:alpha:]_][[:alnum:]_]*=("[^"]*"|'\''[^'\'']*'\''|[^[:space:]]*))[[:space:]]+)*'

# Tangkap kasus model salah tulis alias rtk (mis. "rtk ./mvnw", "rtk ./gradlew", "rtk gradle", "rtk eslint")
MALFORMED_RTK_RE="${SEG_PREFIX}(/[^[:space:]]*/)?rtk[[:space:]]+(\./mvnw|mvnw|\./gradlew|gradle|eslint)([[:space:]]|$)"
HAS_MALFORMED_RTK=0
if printf '%s\n' "$CMD" | grep -Eq "$MALFORMED_RTK_RE"; then
  HAS_MALFORMED_RTK=1
fi

# Loloskan instan perintah tunggal yang sudah memakai rtk dengan benar
if [[ "$HAS_MALFORMED_RTK" -eq 0 && "$CMD" == rtk\ * && "$CMD" != *\&\&* && "$CMD" != *\|\|* && "$CMD" != *\;* && "$CMD" != *$'\n'* ]]; then
  allow
fi

# Loloskan proses server/watch/streaming tanpa salah mendeteksi path seperti src/dev/app.ts
SERVER_WATCH_RE="${SEG_PREFIX}((\./)?gradlew|gradle|(\./)?mvnw|mvn|mvnd|npm|pnpm|yarn|bun|npx|bunx|deno|cargo|just|make|task|tsc|vitest|jest|next|vite|nuxt|astro|remix|ng|hugo|jekyll|rails|php|nodemon|tsx|air)([[:space:]][^;&|]*)?([[:space:]]bootRun|[[:space:]]:[[:alnum:]_:-]+:bootRun|[[:space:]](--)?watch|[[:space:]]-w|[[:space:]]([[:alnum:]_-]+:)?(dev|start|serve|watch)(:[[:alnum:]_-]+)?)([[:space:];|&]|$)"
STREAM_LOG_RE="${SEG_PREFIX}(docker|kubectl)([[:space:]][^;&|]*)?[[:space:]]logs([[:space:]][^;&|]*)?[[:space:]](-f|--follow)([[:space:];|&]|$)"
if printf '%s\n' "$CMD" | grep -Eq "${SERVER_WATCH_RE}|${STREAM_LOG_RE}"; then
  allow
fi

# Blokir hanya 8 kategori perintah berat agar tidak membanjiri konteks
HEAVY_RE="${SEG_PREFIX}("
HEAVY_RE+='((\./)?gradlew|gradle|(\./)?mvnw|mvn|mvnd)([[:space:]]|$)'
HEAVY_RE+='|git([[:space:]]+-(C|c)[[:space:]]+[^[:space:];&|]+|[[:space:]]+--?[[:alnum:]-]+(=[^[:space:];&|]+)?)*[[:space:]]+(diff|log|show)([[:space:]]|$)'
HEAVY_RE+='|gh([[:space:]]+-(R|H)[[:space:]]+[^[:space:];&|]+|[[:space:]]+--?[[:alnum:]-]+(=[^[:space:];&|]+)?)*[[:space:]]+(pr|issue|run)([[:space:]]|$)'
HEAVY_RE+='|(rg|grep|find|tree)([[:space:]]|$)'
HEAVY_RE+='|(npm|pnpm|yarn|bun)[[:space:]]+(run[[:space:]]+)?(test|build|lint|typecheck|check)([[:space:]]|$)'
HEAVY_RE+='|((npx|bunx|pnpm[[:space:]]+(exec|dlx))[[:space:]]+)?(tsc|eslint|vitest|jest|playwright|prisma)([[:space:]]|$)'
HEAVY_RE+='|cargo([[:space:]]+--?[[:alnum:]-]+(=[^[:space:];&|]+)?)*[[:space:]]+(test|build|check|clippy)([[:space:]]|$)'
HEAVY_RE+='|((python3?|uv[[:space:]]+run)[[:space:]]+(-m[[:space:]]+)?)?(pytest|ruff|mypy)([[:space:]]|$)|pip[[:space:]]+list([[:space:]]|$)'
HEAVY_RE+='|go[[:space:]]+(test|build)([[:space:]]|$)|golangci-lint([[:space:]]|$)'
HEAVY_RE+='|dotnet[[:space:]]+(test|build)([[:space:]]|$)|rspec([[:space:]]|$)|rubocop([[:space:]]|$)'
HEAVY_RE+='|docker[[:space:]]+(logs|ps|compose|build)([[:space:]]|$)'
HEAVY_RE+='|kubectl([[:space:]]+-(n|s|context)[[:space:]]+[^[:space:];&|]+|[[:space:]]+--?[[:alnum:]-]+(=[^[:space:];&|]+)?)*[[:space:]]+(logs|describe|get)([[:space:]]|$)'
HEAVY_RE+='|(aws|terraform)([[:space:]]|$)'
HEAVY_RE+=')'

if [[ "$HAS_MALFORMED_RTK" -eq 0 ]] && ! printf '%s\n' "$CMD" | grep -Eq "$HEAVY_RE"; then
  allow
fi

# Normalisasi dulu jika model salah tulis "rtk ./mvnw", "rtk ./gradlew", "rtk gradle", atau "rtk eslint"
PROBE_CMD="$CMD"
if [[ "$HAS_MALFORMED_RTK" -eq 1 ]]; then
  PROBE_CMD=$(printf '%s' "$CMD" | sed -E 's/(^|(&&|\|\||;)[[:space:]]*)([^;&|]*[[:space:]])?(\/[^[:space:]]*\/)?rtk[[:space:]]+(\.\/mvnw|mvnw|\.\/gradlew|gradle|eslint)([[:space:]]|$)/\1\3\5\6/g')
fi

# Gunakan `rtk rewrite` agar alias seperti ./mvnw -> mvn, ./gradlew/gradle -> gradlew, eslint -> lint ditulis tepat
REWRITTEN=$("$RTK_BIN" rewrite -- "$PROBE_CMD" 2>/dev/null)
RC=$?

if [[ "$RC" -eq 2 && -n "$REWRITTEN" ]]; then
  "$JQ_BIN" -nc --arg reason "$REWRITTEN" '{
    decision: "deny",
    reason: $reason
  }'
  exit 0
fi

if [[ ( "$RC" -eq 0 || "$RC" -eq 3 ) && -n "$REWRITTEN" && "$REWRITTEN" != "$CMD" ]]; then
  "$JQ_BIN" -nc --arg cmd "$REWRITTEN" '{
    decision: "deny",
    reason: ("Use rtk. Retry with exact command: " + $cmd)
  }'
  exit 0
fi

allow
