package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"
	"github.com/ollama/ollama/api"
)

func aiRespond(s *discordgo.Session, m *discordgo.MessageCreate, done chan struct{}) {
	defer close(done)
	if cfg.Model == "" {
		sendMessage(s, m, "No model is set")
		return
	}

	client, err := api.ClientFromEnvironment()
	if err != nil {
		log.Fatal(err)
	}

	content := formatMessage(s, m.Message)

	messages = append(messages, api.Message{
		Role:    "user",
		Content: content,
	},
	)

	tools, err := buildTools()
	if err != nil {
		log.Println("failed to build tools:", err)
	}

	ctx := context.Background()
	var fullReply string

	// If the last tool was a respond (sets done to true) no need to respond again
	doneResponse := false
	const maxToolRounds = 5
	for round := 0; round < maxToolRounds; round++ {
		if doneResponse {
			break
		}

		req := &api.ChatRequest{
			Model:    cfg.Model,
			Messages: messages,
			Tools:    tools,
		}

		var response string
		fullReply = ""

		var toolCalls []api.ToolCall

		respFunc := func(resp api.ChatResponse) error {
			response += resp.Message.Content
			fullReply += resp.Message.Content
			// getting tool calls
			if len(resp.Message.ToolCalls) > 0 {
				toolCalls = append(toolCalls, resp.Message.ToolCalls...)
			}
			if utf8.RuneCountInString(response) >= 2000 {
				runes := []rune(response)
				var chunk []rune
				chunk, runes = chunkMessage(runes)
				sendMessage(s, m, string(chunk))
				response = string(runes)
			}
			return nil
		}

		err = client.Chat(ctx, req, respFunc)
		if err != nil {
			log.Fatal(err)
		}
		// Explaination:
		// If a tool call isn't complete before the next generation the API will refuse to
		// respond or output anything so we are only recording what actually outputs something
		// and we are recording it after the tool has finished rather than before.
		// I made the AI use a respond function to work around an issue with some models
		// specifically llama3.2 where it almost always trys to call a tool
		// there are multiple other ways to workaround this but I chose this method because it
		// also allows the model to respond multiple times. Effectively enabling it to make tool
		// calls in the middle of its generation. Though, it apparently has some side effects
		// on smaller models such as llama3.2

		if len(toolCalls) > 0 {
			// TODO: Make any content addition send a message on discord
			var recordedCalls []api.ToolCall
			var toolMessages []api.Message
			for _, call := range toolCalls {
				result, d := dispatchTool(s, m, call)
				doneResponse = d
				if result != "" {
					recordedCalls = append(recordedCalls, call)
					toolMessages = append(toolMessages, api.Message{
						Role:    "tool",
						Content: result,
					})
				}
			}
			if len(recordedCalls) > 0 {
				messages = append(messages, api.Message{
					Role:      "assistant",
					Content:   fullReply,
					ToolCalls: recordedCalls,
				})
				messages = append(messages, toolMessages...)
			} else {
				messages = append(messages, api.Message{
					Role:    "assistant",
					Content: fullReply,
				})
			}
		} else if !doneResponse {
			if response != "" {
				messages = append(messages, api.Message{
					Role:    "assistant",
					Content: fullReply,
				})
				sendMessage(s, m, response)
			}
			break
		}
	}
	saveData()
}

func describeImage(imageURL string) string {
	client, err := api.ClientFromEnvironment()
	if err != nil {
		return err.Error()
	}

	resp, err := http.Get(imageURL)
	if err != nil {
		return err.Error()
	}
	defer func() { _ = resp.Body.Close() }()

	imgBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err.Error()
	}

	req := &api.ChatRequest{
		Model: cfg.VisualModel,
		Messages: []api.Message{
			{
				Role:    "user",
				Content: "Describe this image in detail.",
				Images:  []api.ImageData{imgBytes},
			},
		},
	}

	var description string
	respFunc := func(resp api.ChatResponse) error {
		description += resp.Message.Content
		return nil
	}

	ctx := context.Background()
	if err := client.Chat(ctx, req, respFunc); err != nil {
		return "failed to read image"
	}
	println(description)
	return strings.TrimSpace(description)

}

func formatMessage(s *discordgo.Session, m *discordgo.Message) string {
	content := fmt.Sprintf("%v:%v", m.Author.DisplayName(), decodeMentions(m.Content, s, m.GuildID))

	// Handle images
	for _, a := range m.Attachments {
		if strings.HasPrefix(a.ContentType, "image/") {
			desc := describeImage(a.URL)
			content = fmt.Sprintf("%s\n[attached image]: %s [end of attached image description]", content, desc)
		}
	}
	// Handle replies
	if m.ReferencedMessage != nil {
		messages, _ := s.ChannelMessages(m.ChannelID, 2, "", "", "")
		previous := messages[1]

		if previous.ID != m.ReferencedMessage.ID {
			rMessage := formatMessage(s, m.ReferencedMessage)

			content = fmt.Sprintf("%s\n[referenced message]: %s [end of referenced message]", content, rMessage)
		}
	}
	return content
}
