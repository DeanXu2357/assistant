package task

import (
	"sync"

	"assistant/internal/driver/llm"
)

type Status string

const (
	StatusRunning Status = "running"
	StatusDone    Status = "done"
	StatusFailed  Status = "failed"
)

type Task struct {
	ID     string
	Status Status

	mu      sync.Mutex
	history []llm.Message
}

func New(id string) *Task {
	return &Task{
		ID:     id,
		Status: StatusRunning,
	}
}

func (t *Task) AppendUser(content string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.history = append(t.history, llm.Message{
		Role:    llm.RoleUser,
		Content: content,
	})
}

func (t *Task) AppendAssistant(content string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.history = append(t.history, llm.Message{
		Role:    llm.RoleAssistant,
		Content: content,
	})
}

func (t *Task) History() []llm.Message {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]llm.Message, len(t.history))
	copy(out, t.history)
	return out
}
