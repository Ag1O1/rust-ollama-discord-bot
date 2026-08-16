package main

import (
	"fmt"
	"log"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/ollama/ollama/api"
)

var commands = []*discordgo.ApplicationCommand{
	{
		Name:        "ping",
		Description: "Pings the bot and returns the latency",
	},
	{
		Name:        "print-logs",
		Description: "Prints the logs of the bot to the terminal",
	},

	{
		Name:        "bonk",
		Description: "Bonks the bot and resets memory",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "amount",
				Description: "Amount of messages to delete, deletes all if unspecified",
				Required:    false,
			},
		},
	},
	{
		Name:        "say",
		Description: "Gaslights the bot into thinking it said something",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "message",
				Description: "Message to make the AI say",
				Required:    true,
			},
		},
	},
	{
		Name:        "add-system-msg",
		Description: "Adds a system message to the AI",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "message",
				Description: "Message to add as system message",
				Required:    true,
			},
		},
	},
	{
		Name:        "config",
		Description: "Manage config options",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "model",
				Description: "Set model",
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "visual-model",
				Description: "Set visual model for reading images",
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "system",
				Description: "Set system message",
			},
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "temp",
				Description: "Set temp",
			},
			{
				Type:        discordgo.ApplicationCommandOptionBoolean,
				Name:        "read-all-messages",
				Description: "Set readAllMessages",
			},
		},
	},
	{
		Name:        "allowed-channels",
		Description: "Manage allowed channels",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Name:        "show",
				Description: "Show the allowed channels",
			},
			{
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Name:        "add",
				Description: "Add a channel to the allowed list",
				Options: []*discordgo.ApplicationCommandOption{
					{
						Type:        discordgo.ApplicationCommandOptionChannel,
						Name:        "channel",
						Description: "Channel to add (defaults to current channel)",
						Required:    false,
					},
				},
			},
			{
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Name:        "remove",
				Description: "Remove a channel from the allowed list",
				Options: []*discordgo.ApplicationCommandOption{
					{
						Type:        discordgo.ApplicationCommandOptionChannel,
						Name:        "channel",
						Description: "Channel to remove (defaults to current channel)",
						Required:    false,
					},
				},
			},
		},
	},
}

func registerCommands(s *discordgo.Session) {
	for _, guild := range s.State.Guilds {
		_, err := s.ApplicationCommandBulkOverwrite(s.State.User.ID, guild.ID, commands)
		if err != nil {
			log.Printf("Failed to register Commands: %v", err)
		}
	}
}

func handlePing(s *discordgo.Session, i *discordgo.InteractionCreate) {
	gatewayLatency := s.HeartbeatLatency()
	start := time.Now()
	respond(s, i, "Pinging...")
	apiLatency := time.Since(start)
	_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Content: new(fmt.Sprintf("Pong!\nGateway latency:%v\nAPI latency:%v", gatewayLatency, apiLatency)),
	})
	if err != nil {
		fmt.Println("Failed to edit message", i.ApplicationCommandData().Name)
	}
}

func handlePrintLogs(s *discordgo.Session, i *discordgo.InteractionCreate) {
	for _, message := range messages {
		fmt.Println(message)
	}

	respond(s, i, "Printed logs to terminal")
}

func handleSay(s *discordgo.Session, i *discordgo.InteractionCreate) {
	message := i.ApplicationCommandData().GetOption("message").StringValue()
	messages = append(messages, api.Message{
		Role:    "assistant",
		Content: decodeMentions(message, s, i.GuildID),
	},
	)
	respond(s, i, encodeMentions(s, i.GuildID, message))
}

func handleAddSystemMsg(s *discordgo.Session, i *discordgo.InteractionCreate) {
	message := i.ApplicationCommandData().GetOption("message").StringValue()
	messages = append(messages, api.Message{
		Role:    "system",
		Content: message,
	},
	)
	respond(s, i, "Added system message")
	saveData()
}

func handleBonk(s *discordgo.Session, i *discordgo.InteractionCreate) {
	opt := i.ApplicationCommandData().GetOption("amount")
	var amount int
	if opt != nil {
		amount = int(opt.IntValue())
	}
	if opt == nil || amount == 0 || amount >= len(messages) {
		messages = []api.Message{
			{
				Role:    "system",
				Content: cfg.SystemMessage,
			},
		}
	} else {
		messages = messages[:len(messages)-amount]
	}

	respond(s, i, "OW MY HEAD \n-# Memory has been reset")
	saveData()
}

func handleAllowedChannels(s *discordgo.Session, i *discordgo.InteractionCreate) {
	data := i.ApplicationCommandData()
	option := data.Options[0]
	var msg string

	switch option.Name {
	case "show":
		msg = "Allowed channels:\n"
		if len(cfg.AllowedChannelIDs) == 0 {
			msg = "No channels found in allowed list"
		} else {
			for _, ID := range cfg.AllowedChannelIDs {
				channel := fetchChannel(s, ID)
				msg += channel.Name + "\n"
			}
		}

	case "add":
		channelID := i.ChannelID
		if len(option.Options) > 0 {
			channelID = option.Options[0].ChannelValue(s).ID
		}
		cfg.AllowedChannelIDs = append(cfg.AllowedChannelIDs, channelID)
		channel := fetchChannel(s, channelID)
		msg = fmt.Sprintf("Added channel: %v", channel.Name)

	case "remove":
		channelID := i.ChannelID
		if len(option.Options) > 0 {
			channelID = option.Options[0].ChannelValue(s).ID
		}
		for j, ID := range cfg.AllowedChannelIDs {
			if channelID == ID {
				cfg.AllowedChannelIDs = append(cfg.AllowedChannelIDs[:j], cfg.AllowedChannelIDs[j+1:]...)
				break
			}
		}
		channel := fetchChannel(s, channelID)
		msg = fmt.Sprintf("Removed channel: %v", channel.Name)
	}

	respond(s, i, msg)
	saveConfig()
}

func handleConfig(s *discordgo.Session, i *discordgo.InteractionCreate) {
	data := i.ApplicationCommandData()
	option := data.Options[0]
	var msg string

	switch option.Name {
	case "model":
		model := option.StringValue()
		cfg.Model = model
		msg = fmt.Sprintf("Model set to: %v", model)

	case "visual-model":
		model := option.StringValue()
		cfg.VisualModel = model
		msg = fmt.Sprintf("Visual model set to: %v", model)

	case "system":
		cfg.SystemMessage = option.StringValue()
		messages[0] = api.Message{
			Role:    "system",
			Content: cfg.SystemMessage,
		}
		msg = "System message has been set"

	case "read-all-messages":
		value := option.BoolValue()
		cfg.ReadAllMessages = value
		msg = fmt.Sprintf("Read all message has been set to: %v", value)

	case "temp":
		cfg.Temp = float32(option.IntValue())
		msg = "System message has been set"

	}

	respond(s, i, msg)
	saveConfig()
}

func handleUnkown(s *discordgo.Session, i *discordgo.InteractionCreate) {
	respond(s, i, "Error: unkown command")
}

func respond(s *discordgo.Session, i *discordgo.InteractionCreate, msg string) {

	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: msg,
		},
	})
	if err != nil {
		fmt.Println("Failed to respond to interaction: ", i.ApplicationCommandData().Name)
	}
}
func fetchChannel(s *discordgo.Session, channelID string) *discordgo.Channel {
	channel, err := s.Channel(channelID)
	if err != nil {
		fmt.Printf("Failed to get channel: %v\n", err)
	}
	return channel
}
