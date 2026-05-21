# Kiniri

Personal AI chat. A Next.js UI talks to a local Go harness that proxies to
upstream LLMs (currently Anthropic Claude) and records every exchange to a
SQLite corpus. An Android wrapper loads the same web UI in a WebView.

```
   ┌───────────┐   POST /v1/chat    ┌────────────┐   Messages API   ┌──────────┐
   │  Next.js  │ ─────────────────▶ │  harness   │ ───────────────▶ │ Anthropic│
   │  (useChat)│ ◀──── UI stream ── │  (Go)      │ ◀── stream ───── └──────────┘
   └───────────┘                    │            │
                                    │  SQLite +  │
                                    │  JSON logs │
                                    └────────────┘
   ┌───────────┐
   │  Android  │ ── WebView ──▶ Next.js (http://10.0.2.2:3000 on emulator)
   └───────────┘
```

## Layout

```
apps/
  web/          Next.js 15 + Vercel AI SDK + AI Elements
  android/      Jetpack Compose WebView wrapper
services/
  harness/      Go HTTP daemon: chat proxy + corpus indexer
packages/
  shared-types/ TypeScript wire types used on both sides
docker-compose.yml
Makefile / justfile
```

## Prerequisites

- Node 22+, pnpm 10+
- Go 1.23+
- An Anthropic API key

## Run it

```sh
make install                  # pnpm install + go mod tidy
cp apps/web/.env.local.example apps/web/.env.local
export ANTHROPIC_API_KEY=sk-ant-...
make dev                      # runs harness on :8080 and web on :3000
```

Open <http://localhost:3000>, type a message, and you should see the response
stream in. The corpus accumulates in `./data/corpus.db` and per-conversation
JSON files in `./data/conversations/<conversation_id>/`.

If you prefer [`just`](https://just.systems) over `make`, the same targets are
in `justfile` (`just dev`, `just build`, `just test`).

## Harness CLI

```sh
cd services/harness
go run . serve                                 # default
go run . query "SELECT id, role, content FROM messages LIMIT 5"
go run . export -o corpus.json
```

Environment variables read by the harness:

| Variable               | Default                       | Purpose                                                      |
| ---------------------- | ----------------------------- | ------------------------------------------------------------ |
| `ANTHROPIC_API_KEY`    | _(required)_                  | Auth for the upstream Messages API                            |
| `ANTHROPIC_MODEL`      | `claude-sonnet-4-6`           | Model id passed upstream                                      |
| `ANTHROPIC_MAX_TOKENS` | `4096`                        | `max_tokens` cap on the upstream call                         |
| `HARNESS_SYSTEM_PROMPT`| `You are a helpful assistant.`| System prompt the harness prepends; web app stays oblivious   |
| `HARNESS_ADDR`         | `:8080`                       | Listen address                                                |
| `HARNESS_DATA_DIR`     | `./data`                      | Root for the SQLite DB and per-conversation JSON              |
| `HARNESS_DB_PATH`      | `<data_dir>/corpus.db`        | SQLite path override                                          |
| `HARNESS_DEBUG`        | _(unset)_                     | If set, slog logs at debug level                              |

## Corpus schema

Four tables. Each captures the raw JSON payload alongside extracted columns,
so the schema can evolve without losing fidelity.

- `conversations(id, created_at, updated_at)`
- `requests(id, conversation_id, created_at, model, system_prompt, raw_json)`
- `responses(id, request_id, created_at, content_text, stop_reason,
   input_tokens, output_tokens, raw_json)`
- `messages(id, conversation_id, request_id, role, content, parts_json,
   position, created_at)`

Captures are idempotent: re-running with the same `id`s is a no-op.

## AI Elements

The web app ships with a hand-rolled markdown renderer + Prism code blocks so
it works out of the box. To layer Vercel's
[AI Elements](https://ai-sdk.dev/elements) on top:

```sh
cd apps/web
pnpm dlx ai-elements@latest add
```

That bootstraps shadcn-style components into `apps/web/components/ai-elements`
which you can wire into `components/chat.tsx`.

## Docker

```sh
ANTHROPIC_API_KEY=sk-ant-... docker compose up --build
```

This builds the harness image and runs the web app in dev mode against it.

## Android

See [`apps/android/README.md`](apps/android/README.md). The build is intended
to be opened in Android Studio.

## License

MIT — see [LICENSE](LICENSE).
