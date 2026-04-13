package cmd

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"assistant/internal/driver/discord"
	"assistant/internal/driver/llm/ollama"
	"assistant/internal/task"
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Start the assistant Discord bot",
	RunE:  runBot,
}

func init() {
	runCmd.Flags().String("discord-token", "", "Discord bot token")
	runCmd.Flags().String("ollama-endpoint", "http://localhost:11434", "Ollama API endpoint")
	runCmd.Flags().String("ollama-model", "gemma4", "Ollama model name")

	_ = viper.BindPFlag("discord.token", runCmd.Flags().Lookup("discord-token"))
	_ = viper.BindPFlag("ollama.endpoint", runCmd.Flags().Lookup("ollama-endpoint"))
	_ = viper.BindPFlag("ollama.model", runCmd.Flags().Lookup("ollama-model"))

	viper.SetDefault("ollama.endpoint", "http://localhost:11434")
	viper.SetDefault("ollama.model", "gemma4")

	rootCmd.AddCommand(runCmd)
}

func runBot(_ *cobra.Command, _ []string) error {
	token := viper.GetString("discord.token")
	if token == "" {
		return fmt.Errorf("discord token is required (set via --discord-token, config file discord.token, or env ASSISTANT_DISCORD_TOKEN)")
	}
	endpoint := viper.GetString("ollama.endpoint")
	model := viper.GetString("ollama.model")

	ollamaClient := ollama.New(endpoint)

	handler := task.NewHandler(ollamaClient, nil, model)

	bot, err := discord.New(token, handler.HandleMessage)
	if err != nil {
		return fmt.Errorf("create discord bot: %w", err)
	}
	handler.SetBot(bot)

	if err := bot.Start(); err != nil {
		return fmt.Errorf("start discord bot: %w", err)
	}
	log.Printf("bot started (model=%s, endpoint=%s)", model, endpoint)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	log.Println("shutting down...")
	return bot.Stop()
}
