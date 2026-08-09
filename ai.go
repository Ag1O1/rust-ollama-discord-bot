package main

import (
	"context"
	"fmt"
	"log"
	"regexp"

	"github.com/bwmarrin/discordgo"
	"github.com/ollama/ollama/api"
)

func getResponse(s *discordgo.Session, m *discordgo.MessageCreate, done chan struct{}, response *string) {
	defer close(done)
	if cfg.Model == "" {
		*response = "No model is set"
		return
	}

	client, err := api.ClientFromEnvironment()
	if err != nil {
		log.Fatal(err)
	}

	messages = append(messages, api.Message{
		Role:    "user",
		Content: fmt.Sprintf("%v:%v", m.Author.DisplayName(), filterText(m.Content, s, m.GuildID)),
	},
	)
	ctx := context.Background()
	req := &api.ChatRequest{
		Model:    cfg.Model,
		Messages: messages,
	}
	var fullResponse string
	respFunc := func(resp api.ChatResponse) error {
		fullResponse += resp.Message.Content
		return nil
	}

	err = client.Chat(ctx, req, respFunc)
	if err != nil {
		log.Fatal(err)
	}

	messages = append(messages, api.Message{
		Role:    "assistant",
		Content: fullResponse,
	},
	)

	saveData()
	fmt.Println(fullResponse)
	*response = fullResponse
}

func filterText(str string, s *discordgo.Session, guildID string) string {
	mentionRegex := regexp.MustCompile(`<@!?(\d+)>`)
	return mentionRegex.ReplaceAllStringFunc(str, func(match string) string {
		id := mentionRegex.FindStringSubmatch(match)[1]
		member, err := s.GuildMember(guildID, id)
		if err != nil {
			return "@Unknown"
		}
		return "@" + member.DisplayName()
	})
}
