package task

import (
	"context"
	"io"
	"log"
	"strings"
	"sync"
	"time"

	"assistant/internal/driver/discord"
	"assistant/internal/driver/llm"
)

const (
	discordMaxLen   = 2000
	editInterval    = 1500 * time.Millisecond
	editCharTrigger = 100
)

type Handler struct {
	completer llm.StreamCompleter
	bot       *discord.Bot
	model     string

	mu    sync.RWMutex
	tasks map[string]*Task
}

func NewHandler(completer llm.StreamCompleter, bot *discord.Bot, model string) *Handler {
	return &Handler{
		completer: completer,
		bot:       bot,
		model:     model,
		tasks:     make(map[string]*Task),
	}
}

func (h *Handler) SetBot(bot *discord.Bot) {
	h.bot = bot
}

func (h *Handler) HandleMessage(channelID, content string) {
	t := h.getOrCreateTask(channelID)
	t.AppendUser(content)

	msgID, err := h.bot.SendMessage(channelID, "...")
	if err != nil {
		log.Printf("send placeholder: %v", err)
		return
	}

	_ = h.bot.StartTyping(channelID)

	req := llm.CompletionRequest{
		Model:    h.model,
		Messages: t.History(),
	}

	stream, err := h.completer.CompleteStream(context.Background(), req)
	if err != nil {
		log.Printf("start stream: %v", err)
		_ = h.bot.EditMessage(channelID, msgID, "Error: failed to get response")
		return
	}
	defer func() { _ = stream.Close() }()

	h.streamToDiscord(channelID, msgID, t, stream)
}

func (h *Handler) streamToDiscord(channelID, msgID string, t *Task, stream llm.TokenStream) {
	var buf strings.Builder
	lastEditLen := 0
	ticker := time.NewTicker(editInterval)
	defer ticker.Stop()

	flushEdit := func() {
		content := buf.String()
		if len(content) == lastEditLen {
			return
		}

		if len(content) > discordMaxLen {
			current := content[:discordMaxLen]
			_ = h.bot.EditMessage(channelID, msgID, current)

			overflow := content[discordMaxLen:]
			newMsgID, err := h.bot.SendMessage(channelID, overflow)
			if err != nil {
				log.Printf("send overflow message: %v", err)
				return
			}
			msgID = newMsgID
			buf.Reset()
			buf.WriteString(overflow)
			lastEditLen = len(overflow)
			return
		}

		_ = h.bot.EditMessage(channelID, msgID, content)
		lastEditLen = len(content)
	}

	for {
		token, err := stream.Next()
		if err != nil {
			if err != io.EOF {
				log.Printf("stream next: %v", err)
			}
			break
		}

		buf.WriteString(token)

		if buf.Len()-lastEditLen >= editCharTrigger {
			flushEdit()
			ticker.Reset(editInterval)
			continue
		}

		select {
		case <-ticker.C:
			flushEdit()
		default:
		}
	}

	flushEdit()
	t.AppendAssistant(buf.String())
}

func (h *Handler) getOrCreateTask(channelID string) *Task {
	h.mu.RLock()
	t, ok := h.tasks[channelID]
	h.mu.RUnlock()
	if ok {
		return t
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if t, ok := h.tasks[channelID]; ok {
		return t
	}

	t = New(channelID)
	h.tasks[channelID] = t
	return t
}
