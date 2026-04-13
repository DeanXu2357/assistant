package llm

import "context"

type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

type Message struct {
	Role    Role   `json:"role"`
	Content string `json:"content"`
}

type CompletionRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type CompletionResponse struct {
	Content string `json:"content"`
}

type Completer interface {
	Complete(ctx context.Context, req CompletionRequest) (CompletionResponse, error)
}

type TokenStream interface {
	Next() (string, error)
	Close() error
}

type StreamCompleter interface {
	CompleteStream(ctx context.Context, req CompletionRequest) (TokenStream, error)
}
