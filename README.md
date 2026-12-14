# GoCode

Go Code is an AI coding assistant that uses Large Language Models (LLMs) to
understand code and perform actions through tool calls.

The entry point for your `gocode` implementation is in `src/main.go`.

Originally started as a solution for the challenge ["Build Your own Claude Code"](https://codecrafters.io/challenges/claude-code) by [Codecrafters](https://codecrafters.io).

```
Note: Optimized for local model. Tested with qwen3.5:9b model running through ollama Q4_K_M quantization on a `RTX 3070` with `8GB vram`
```

## Get Started

- Ensure you have `go (1.26)` installed locally.
- Add 

### MacOS and linux

- Run `./start_gocode.sh` to build and run `gocode`, which is implemented in `src/main.go`.

OR

- Run `go run ./src` in the root directory

### Windows

- On Windows, run `start_gocode.bat` to build and run `gocode`.

OR

- Run `go run .\src\` in the root directory.

- Use commandline argument `-p "<your prompt>"` to run agent loop for your prompt.
- Use without params to use the TUI

## Application settings

Create `gocode/settings.json` in the OS user config directory to change the
defaults below. On Linux the usual path is `~/.config/gocode/settings.json`.
You can omit any field. Restart GoCode after you edit the file.

```json
{
  "stream-timeout": "5m",
  "tool-execution-timeout": "5m",
  "jev-request-timeout": "5s",
  "message-size-limit": 255,
  "tool-result-log-trunc-limit": 300,
  "jev-model-name": "jev-latest",
  "jev-endpoint": "https://api.typesafe.ai/v1/systemone",
  "local-llm-endpoint": "http://localhost:8080/v1",
  "model-name": "system"
}
```

Use positive durations such as `"30s"` or `"2m30s"`. The message limit counts
messages, including tool results, and must be at least 3. The log limit counts
bytes and can be zero. `OPENROUTER_BASE_URL` overrides `local-llm-endpoint`.
The `model-name` setting selects the Chat Completions model.

## Sign in with ChatGPT

Run `go run ./src -login`, then open the underlined **Continue with ChatGPT**
link to sign in. The link uses OSC 8, with explicit underline and color.
In Ghostty on macOS, use Cmd+click. If your terminal does not support clickable
links, copy the URL printed below it into your browser on the same computer. Sign-in
waits up to five minutes; use Ctrl+C to cancel. Keep the URL private because a
returning sign-in can include the saved ID token.

This saves one account's issued client ID, verified identity, tokens, granted scopes, and expiry
in `gocode/siwc.json` under the OS user config directory. GoCode writes compact,
unencrypted JSON with owner-only permissions on Unix (`0600`). Other programs
running as the same user can read this file. Keep it private.

GoCode moves old sign-in data from `settings.json` to `siwc.json` when it loads
settings. If the files contain different sign-in data, migration stops and
keeps both files.

Run the same command to sign in again with the saved registration and host ID.
If token exchange or verification fails after registration, its issued client ID
is saved as pending and reused on retry. Credentials become active only after
verification succeeds.
The command stops after sign-in. It does not change the current Chat Completions
client or call the Responses API. Token refresh and inference are not wired yet.


## Jev API

The `src/jev` package uses Go's standard HTTP library to call the
[TypeSafe API](https://docs.typesafe.ai/api). Set `TYPESAFE_API_KEY` in the
environment before you create a client. No extra dependencies are needed.

Pass a slice of primitive questions. The result is a slice of answers in the
same order. The state and instructions can be strings, objects, or arrays.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/t3snake/gocode/src/jev"
)

func main() {
	client, err := jev.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	answers, err := client.Evaluate(context.Background(), "My payment failed.", []jev.Question{
		{Type: jev.Noul, Instructions: "Is this urgent?"},
		{
			Type: jev.Choice, Instructions: "Which team should handle this?",
			Criteria: map[string]any{"billing": "Payments and refunds", "technical": nil},
		},
		{
			Type: jev.Score, Instructions: "How frustrated is the customer?",
			Criteria: []string{"Calm", "Frustrated", "Very angry"},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(answers[0].Noul, answers[1].Choice, answers[2].Score)
}
```

Noul returns a probability from 0 to 1. Choice returns an option name. Score
returns a weighted level index. Answers also retain the probabilities,
confidence, and legend where the API provides them.

The default model is `jev-latest`. Set `client.Model` to select another model.
The default HTTP timeout is one minute. Use the context to cancel a request,
or set `client.HTTPClient` to supply your own HTTP client. HTTP failures return
`*jev.APIError` with the status code and response body. Requests are not retried
automatically; use backoff before retrying status 429 or 529.

## Architecture

```mermaid
flowchart TD
    User["User"] --> Main["src/main.go<br/>Read flags and start logging"]

    Main -->|"-p prompt"| CLI["CLI mode<br/>stdout / stderr"]
    Main -->|"No -p flag"| TUI["src/tui<br/>Bubble Tea event loop<br/>Chat display and input"]

    CLI -->|"Prompt"| Agent
    Agent -->|"Streamed text and errors"| CLI
    TUI -->|"Prompt and cancellation context"| Agent
    Agent -->|"Llm2Tui channel<br/>Text, usage, tool requests"| TUI
    TUI -->|"Tui2Llm channel<br/>Tool approval"| Agent

    Agent["src/chatcompletion<br/>RunAgentLoop<br/>Message history for each run"]
    Agent -->|"Messages and tool definitions<br/>OpenAI Go SDK"| LLM["OpenAI-compatible model server<br/>Default: localhost:3434/v1"]
    LLM -->|"Streamed response and tool calls"| Agent

    Agent -->|"Execute tool calls in order"| Tools["src/tools<br/>Parse arguments and dispatch"]
    Tools -->|"Results or errors<br/>Added to next model request"| Agent

    Tools --> Read["read_file"]
    Tools --> Write["write_file"]
    Tools --> Command["run_command_on_terminal"]
    Read --> Files[("Local files")]
    Write --> Files
    Command --> Shell["OS process<br/>Windows: PowerShell<br/>Other systems: Bash"]

    Core["src/core<br/>Shared types, writers,<br/>timeouts and errors"]
    Core -.-> Agent
    Core -.-> TUI

    Main --> Logger["src/logger"]
    Agent --> Logger
    TUI --> Logger
    Logger --> Log[("sessionLog.txt")]
```
