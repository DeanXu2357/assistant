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
go vet ./...
```

## Architecture

Go CLI application built with [Cobra](https://github.com/spf13/cobra). Scaffolded via `cobra-cli`.

- `main.go` — entry point, calls `cmd.Execute()`
- `cmd/` — Cobra command definitions. Add new subcommands here (use `cobra-cli add <name>`)
- `internal/` — private application logic, not importable by external modules
  - `internal/task/` — task domain (in progress)
