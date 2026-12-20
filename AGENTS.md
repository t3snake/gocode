# GoCode

GoCode is a Go coding agent with a Bubble Tea TUI and a prompt mode.

## Change policy

- Keep the change focused. Prefer direct Go code and the standard library. Leave unrelated cleanup for a separate change.
- Distinguish a bad model decision from a bug in GoCode. Do not add heuristics, retry limits, or prompt rules to correct one model's behavior unless asked.
- Do not add tests, mocks, or test infrastructure unless explicitly requested.
- Use `snake_case` for local variables and unexported fields, `camelCase` for unexported types, and `PascalCase` for exported names. Preserve existing APIs.
- Use short, direct explanations. Prefer ASD-STE100 wording where practical.
- Do not read `research/` unless explicitly asked. Treat `build/`, `sessionLog.txt`, and `review-md-files/` as generated output.

## Runtime

- Start at `src/main.go`. Both `-p` and the TUI call `llmapi.RunAgentLoop` in `src/llmapi/llm.go` (Chat Completions). `-login` saves credentials and exits. It does not switch inference to `responses.go`.
- Keep API history separate from TUI display state. Preserve the full assistant message and follow it with one result per tool call, matched by ID. The two sides communicate through `src/core/bridge_types.go`.
- Keep tool schemas and dispatch in `src/tools/tools.go` in sync with `registerTools` in `src/llmapi/llm.go`. Tools run in order and inherit the working directory.
- Check `src/core/config.go` for model and endpoint defaults and `GetClient` for environment overrides. Never print credentials, sign-in URLs, or the contents of `settings.json`.

## Verify changes

Run from the repository root with the Go version in `go.mod`. Format changed Go files with `gofmt`, then run `go vet ./...` and build:

- macOS/Linux: `mkdir -p build && go build -o build/gocode ./src`
- Windows: `go build -o build/gocode.exe ./src`

Use `-h` to check the CLI without contacting a model. Ask before running a live prompt: both modes can write files and run commands without confirmation, and `src/jev` can send the first prompt to TypeSafe. Report what you checked and what remains unverified.
