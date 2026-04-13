# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Run

```bash
go build -o assistant .
go run .
```

## Test

```bash
go test ./...                  # all tests
go test ./internal/task/...    # single package
go test -run TestName ./...    # single test
```

## Lint

```bash
go tool golangci-lint run ./...
```

## Architecture

Go CLI application built with [Cobra](https://github.com/spf13/cobra). Scaffolded via `cobra-cli`.

- `main.go` — entry point, calls `cmd.Execute()`
- `cmd/` — Cobra command definitions (`cmd/run.go` is the main `assistant run` command)
- `internal/driver/llm/` — LLM provider interfaces (`Completer`, `StreamCompleter`, `TokenStream`)
  - `internal/driver/llm/ollama/` — Ollama implementation (HTTP, streaming via NDJSON)
- `internal/driver/discord/` — Discord bot driver (discordgo wrapper)
- `internal/task/` — Task lifecycle, conversation history, and handler glue logic
