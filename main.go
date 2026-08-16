package main

import (
	"fmt"
	"os"

	"github.com/bwmarrin/discordgo"
	"github.com/ollama/ollama/api"
)

type config struct {
	AllowedChannelIDs []string
	Model             string
	VisualModel       string
	SystemMessage     string
	ReadAllMessages   bool
	Temp              float32
}

var cfg config = config{
	Model:           "",
	VisualModel:     "",
	SystemMessage:   "",
	ReadAllMessages: true,
	Temp:            0.8,
}

var messages = []api.Message{
	{
		Role:    "system",
		Content: cfg.SystemMessage,
	},
}

/*
func getWeather(city string) string {
	// pretend this hits a real API
	return fmt.Sprintf("It's sunny and 28°C in %s", city)
}
*/

func main() {
	loadData()
	loadConfig()
	token := os.Getenv("DISCORD_TOKEN")

	if token == "" {
		fmt.Println("No token provided. Set the DISCORD_TOKEN environment variable.")
		return
	}
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		fmt.Println("error creating Discord session,", err)
		return
	}

	dg.AddHandler(messageCreate)

	dg.AddHandler(interactionHandler)

	err = dg.Open()
	if err != nil {
		fmt.Println("Error opening connection,", err)
		return
	}
	defer func() {
		err := dg.Close()
		if err != nil {
			fmt.Println("Error closing connection,", err)
		}

	}()

	registerCommands(dg)
	fmt.Println("Bot is now running. Press CTRL+C to exit.")

	select {}
}
