package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"
	readability "github.com/go-shiori/go-readability"
	"github.com/ollama/ollama/api"
)

const readWebsiteJSON = `{
	"type": "function",
	"function": {
		"name": "read_website",
		"description": "Read a website from URL",
		"parameters": {
			"type": "object",
			"required": ["url"],
			"properties": {
			"url": {"type": "string", "description": "url to read, example: https://google.com"}
			}
		}
	}
}`

const searchToolJSON = `{
	"type": "function",
	"function": {
		"name": "search",
		"description": "Search the web via SearXNG",
		"parameters": {
			"type": "object",
			"required": ["query"],
			"properties": {
				"query": {"type": "string", "description": "search query"}
			}
		}
	}
}`

const respondToolJSON = `{
	"type": "function",
	"function": {
		"name": "respond",
		"description": "send a message to the user.",
		"parameters": {
			"type": "object",
			"properties": {}
		}
	}
}`

func buildTools() (api.Tools, error) {
	raw := []string{searchToolJSON, respondToolJSON, readWebsiteJSON}
	tools := make(api.Tools, 0, len(raw))
	for _, r := range raw {
		var t api.Tool
		if err := json.Unmarshal([]byte(r), &t); err != nil {
			return nil, err
		}
		tools = append(tools, t)
	}
	return tools, nil
}

func dispatchTool(s *discordgo.Session, m *discordgo.MessageCreate, client *api.Client, ctx context.Context, call api.ToolCall) (string, bool) {
	log.Printf("Attempting to run tool: %s ", call.Function.Name)
	switch call.Function.Name {
	case "respond":
		req := &api.ChatRequest{
			Model:    cfg.Model,
			Messages: messages,
		}
		var response string
		var fullReply string
		respFunc := func(resp api.ChatResponse) error {
			response += resp.Message.Content
			print(resp.Message.Content)
			fullReply += resp.Message.Content
			if utf8.RuneCountInString(response) >= 2000 {
				runes := []rune(response)
				var chunk []rune
				chunk, runes = chunkMessage(runes)
				sendMessage(s, m, string(chunk))
				response = string(runes)
			}
			return nil
		}
		err := client.Chat(ctx, req, respFunc)
		if err != nil {
			log.Fatal(err)
		}
		messages = append(messages, api.Message{
			Role:    "assistant",
			Content: fullReply,
		})

		sendMessage(s, m, response)
		saveData()
		return "", true

	case "read_website":
		urlVal, _ := call.Function.Arguments.Get("url")
		targetURL, ok := urlVal.(string)
		if !ok {
			return "error: invalid url argument", false
		}
		sendMessage(s, m, fmt.Sprintf("Reading: %s", targetURL))
		content, err := readWebsite(targetURL)
		if err != nil {
			return fmt.Sprintf("error: failed to read page: %v", err), false
		}
		return content, false

	case "search":

		queryVal, _ := call.Function.Arguments.Get("query")
		sendMessage(s, m, fmt.Sprintf("Looking up: %s", queryVal))
		query, ok := queryVal.(string)
		if !ok {
			return "error: invalid query argument", false
		}
		const maxTries = 5
		var res string
		var err error
		for i := 0; i < maxTries; i++ {
			res, err = searxngSearch(query)
			if err == nil {
				println("search sucess!")
				return res, false
			}
			println("search failed, retrying...")
		}
		sendMessage(s, m, fmt.Sprintf("error: search failed: %v", err))
		return fmt.Sprintf("error: search failed: %v", err), false

	default:
		return fmt.Sprintf("error: unknown tool %s", call.Function.Name), false
	}
}

func readWebsite(targetURL string) (string, error) {
	article, err := readability.FromURL(targetURL, 15*time.Second)
	if err != nil {
		return "", err
	}

	text := article.TextContent
	const maxLen = 4000
	if len(text) > maxLen {
		text = text[:maxLen] + "... [trancated]"
	}
	println(text)
	return fmt.Sprintf("Title: %s\n\n%s", article.Title, text), nil
}

// This search is built for my specific instance of searxng which i put under a key so only i can access it
func searxngSearch(query string) (string, error) {
	searxng_link := os.Getenv("SEARXNG_LINK")
	if searxng_link == "" {
		log.Println("Searxng link not set.")
		return "", errors.New("searxng link not set")
	}
	u := fmt.Sprintf(searxng_link, url.QueryEscape(query))
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	authHeader := os.Getenv("SEARXNG_AUTH_HEADER")
	authValue := os.Getenv("SEARXNG_AUTH_VALUE")

	if authHeader != "" && authValue != "" {
		req.Header.Set(authHeader, authValue)
	} else {
		log.Println("Searxng auth header and/or value are not set!")
		return "", errors.New("searxng auth header and/or value are not set")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	var result struct {
		Results []struct {
			Title   string `json:"title"`
			URL     string `json:"url"`
			Content string `json:"content"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	var sb strings.Builder
	for i, r := range result.Results {
		if i >= 5 {
			break
		}
		fmt.Fprintf(&sb, "%s - %s\n%s\n\n", r.Title, r.URL, r.Content)
	}
	return sb.String(), nil
}
