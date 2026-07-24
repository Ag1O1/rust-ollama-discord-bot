package main

import (
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"
	"github.com/ollama/ollama/api"
)

func interactionHandler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}

	switch i.ApplicationCommandData().Name {
	case "ping":
		handlePing(s, i)
	case "print-logs":
		handlePrintLogs(s, i)
	case "say":
		handleSay(s, i)
	case "add-system-msg":
		handleAddSystemMsg(s, i)
	case "bonk":
		handleBonk(s, i)
	case "allowed-channels":
		handleAllowedChannels(s, i)
	case "config":
		handleConfig(s, i)
	default:
		handleUnkown(s, i)
	}
}

func messageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	if !slices.Contains(cfg.AllowedChannelIDs, m.ChannelID) {
		return
	}

	Mentions := false
	for _, user := range m.Mentions {
		if user.ID == s.State.User.ID {
			Mentions = true
		}
	}
	if Mentions || (m.ReferencedMessage != nil && m.ReferencedMessage.Author.ID == s.State.User.ID) {
		done := make(chan struct{})
		var response string

		ticker := time.NewTicker(9 * time.Second)
		_ = s.ChannelTyping(m.ChannelID)
		go getResponse(s, m, done, &response)

	loop:
		for {
			select {
			case <-ticker.C:
				_ = s.ChannelTyping(m.ChannelID)
			case <-done:
				break loop
			}
		}

		if utf8.RuneCountInString(response) > 2000 {
			runes := []rune(response)
			for len(runes) > 0 {
				if len(runes) <= 2000 {
					_, _ = s.ChannelMessageSend(m.ChannelID, string(runes))
					break
				}

				var chunk []rune
				window := runes[:2000]
				lastNewline := -1

				for i := len(window) - 1; i >= 0; i-- {
					if window[i] == '\n' {
						lastNewline = i
						break
					}
				}

				if lastNewline == -1 {
					chunk = window
					runes = runes[2000:]
				} else {
					chunk = window[:lastNewline]
					runes = runes[lastNewline:]
				}

				_, _ = s.ChannelMessageSend(m.ChannelID, string(chunk))
			}
		} else {
			_, _ = s.ChannelMessageSend(m.ChannelID, response)
		}
		//_, _ = s.ChannelMessageSend(m.ChannelID, response)
		ticker.Stop()
	} else if cfg.ReadAllMessages {
		messages = append(messages, api.Message{
			Role:    "user",
			Content: fmt.Sprintf("%v:%v", m.Author.Username, filterText(m.Content, s, m.GuildID)),
		})
	}
}
