package main

import (
	"log"
	"regexp"
	"strings"

	"github.com/bwmarrin/discordgo"
)

func sendMessage(s *discordgo.Session, m *discordgo.MessageCreate, content string) {
	content = encodeMentions(s, m.GuildID, content)
	runes := []rune(content)

	for len(runes) > 0 {
		var chunk []rune
		chunk, runes = chunkMessage(runes)

		if _, err := s.ChannelMessageSend(m.ChannelID, string(chunk)); err != nil {
			log.Printf("Failed to send message %v", err)
		}

	}
}

func chunkMessage(runes []rune) (chunk, rest []rune) {
	if len(runes) <= 2000 {
		return runes, nil
	}
	window := runes[:2000]
	lastNewline := -1

	for i := len(window) - 1; i >= 0; i-- {
		if window[i] == '\n' {
			lastNewline = i
			break
		}
	}

	if lastNewline == -1 {
		return window, runes[2000:]
	}
	return window[:lastNewline], runes[lastNewline:]
}

func encodeMentions(s *discordgo.Session, guildID, content string) string {
	matches := regexp.MustCompile(`@([A-Za-z0-9_.-]+)`).FindAllStringSubmatch(content, -1)

	if len(matches) == 0 {
		return content
	}

	for _, match := range matches {
		name := match[1]
		member, err := s.GuildMembersSearch(guildID, name, 1)
		if err != nil || len(member) == 0 {
			continue
		}
		content = strings.ReplaceAll(
			content,
			"@"+name,
			"<@"+member[0].User.ID+">",
		)

	}

	return content
}

func decodeMentions(str string, s *discordgo.Session, guildID string) string {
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
