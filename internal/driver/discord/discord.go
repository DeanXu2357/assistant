package discord

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
)

type MessageHandler func(channelID, content string)

type Bot struct {
	session *discordgo.Session
	handler MessageHandler
}

func New(token string, handler MessageHandler) (*Bot, error) {
	session, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, fmt.Errorf("create discord session: %w", err)
	}

	session.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsDirectMessages | discordgo.IntentsMessageContent

	bot := &Bot{
		session: session,
		handler: handler,
	}

	session.AddHandler(bot.onMessageCreate)

	return bot, nil
}

func (b *Bot) Start() error {
	return b.session.Open()
}

func (b *Bot) Stop() error {
	return b.session.Close()
}

func (b *Bot) SendMessage(channelID, content string) (string, error) {
	msg, err := b.session.ChannelMessageSend(channelID, content)
	if err != nil {
		return "", fmt.Errorf("send message: %w", err)
	}
	return msg.ID, nil
}

func (b *Bot) EditMessage(channelID, messageID, content string) error {
	_, err := b.session.ChannelMessageEdit(channelID, messageID, content)
	if err != nil {
		return fmt.Errorf("edit message: %w", err)
	}
	return nil
}

func (b *Bot) StartTyping(channelID string) error {
	return b.session.ChannelTyping(channelID)
}

func (b *Bot) onMessageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}
	if m.Content == "" {
		return
	}
	b.handler(m.ChannelID, m.Content)
}
