# Architecture

## Overview

Assistant is a general-purpose agent assistant system. The core idea is to treat agents the way an OS kernel treats processes: provide a standardized execution unit (Task), manage shared resources (context window, IO), and let external agents plug in through well-defined adapter interfaces.

The system decouples capabilities that are typically tightly bound in monolithic agent frameworks — context management, tool invocation, permission control, and IO — into independently replaceable modules.

## Core Analogy: Agent OS Kernel

| Linux Concept | Assistant Equivalent |
|---|---|
| Process (PID, PPID, state) | Task (ID, parent, lifecycle state) |
| Virtual memory | Context window (managed by context controller) |
| File descriptors | Driver handles (abstract IO references) |
| fork/exec | Sub-agent spawning via interface + context controller |
| Scheduler | Context orchestrator (decides LLM compute allocation) |
| Signals | Task control signals (cancel, pause) |

## Modules

### Task (`internal/task/`)

The fundamental work unit. A Task is intentionally thin — it carries identity, lifecycle state, parent relationship, and references to driver handles. It does **not** contain workflow logic, just as a process struct does not contain program logic.

Sub-agent spawning is not a Task-level concern. Whether a task can spawn children is determined by the interaction between the adapter interface and the context controller.

### Context Controller (`internal/context/`)

Manages two coupled concerns under a single module:

- **Window Manager** — Token budget, compression, summarization strategy. Decides "does it fit?"
- **State Registry** — Cross-task state visibility, isolation. Decides "should this task see it?"

These are bundled because cache control sits at their intersection: cache hit/miss depends on both available token space and visibility rules. Internally, the two concerns can be separated, but they must coordinate on caching decisions.

**Prompt-aware scheduling (future):** Inspired by the Linux runqueue, tasks sharing the same system prompt prefix should be batched together to maximize LLM provider KV cache hits. Implementation is deferred pending research on provider-specific cache behaviors (e.g., Anthropic prompt caching TTL and prefix matching vs. OpenAI's mechanism).

### Drivers (`internal/driver/`)

IO adapters with minimal, domain-specific interfaces. Each interface covers exactly one capability:

```go
type MessageSender interface {
    Send(ctx context.Context, msg Message) error
}

type MessageReceiver interface {
    Receive(ctx context.Context) (<-chan Message, error)
}

type FileReader interface {
    Read(ctx context.Context, ref FileRef) (io.ReadCloser, error)
}
```

A Discord driver implements `MessageSender` + `MessageReceiver`. A file driver implements `FileReader` + `FileWriter`. Tasks access IO through these interfaces, never through concrete driver types.

### Harness & Permissions (`internal/harness/`)

Execution sandbox and permission control for tasks. Design is deferred — not yet researched.

### Public Adapter Interface (`api/`)

Sits outside `internal/` intentionally. This is the integration contract: external agents import this package to implement adapters that plug into the system. Defines the types and interfaces that third-party code depends on.

### Evaluation Pipeline (`eval/`)

Python-based, CI-only. Not part of the Go runtime.

- **DSPy** — Systematic prompt optimization. Produces stable system prompts for various agent roles.
- **RAGAS** — Regression evaluation. Validates that prompt changes don't degrade agent quality.

The Go system consumes the outputs (optimized prompts); it never calls Python at runtime.

## Session Model

### Initial (single-user)

On startup, the system creates a single root Task to serve one user. When the user opens a new session:

1. A new Task is spawned.
2. The current root Task persists important state (via a snapshot mechanism) and shuts down.
3. The new Task becomes root.

```
[startup] → root Task A (serving)
                │
            new session requested
                │
            spawn Task B
                │
            Task A: snapshot → shutdown
                │
            root = Task B (serving)
```

The snapshot mechanism requires tasks to declare what state needs to be preserved — a system-level concern, not left to individual agent implementations.

```go
type Persistable interface {
    Snapshot() ([]byte, error)
    Restore([]byte) error
}
```

### Future

Iterate toward multi-session support, allowing concurrent root tasks serving multiple users.

## Proposed Package Layout

```
assistant/
├── cmd/                    # CLI entry points (Cobra)
├── internal/
│   ├── task/               # Task definition, lifecycle, registry
│   ├── context/            # Context controller (window + state)
│   ├── harness/            # Execution sandbox, permission control
│   └── driver/             # Driver interfaces + built-in implementations
│       ├── driver.go       # Shared interface definitions
│       ├── discord/
│       └── file/
├── api/                    # Public adapter interface (importable by external agents)
├── eval/                   # DSPy/RAGAS pipeline (Python, CI-only)
├── docs/
└── CLAUDE.md
```
