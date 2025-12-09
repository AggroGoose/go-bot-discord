package bot

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"

	"github.com/bwmarrin/discordgo"
)

var BotToken string

func Run() {
	discord, err := discordgo.New("Bot " + BotToken)
	if err != nil {
		log.Fatal(err)
	}

	discord.AddHandler(newMessage)

	discord.Open()
	defer discord.Close()

	fmt.Println("Bot is running...")
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c
}

func newMessage(discord *discordgo.Session, message *discordgo.MessageCreate) {
	if message.Author.ID == discord.State.User.ID {
		return
	}
	if message.Content[0] != '!' {
		return
	}
	arguments := strings.Fields(message.Content)

	switch arguments[0] {
	case "!help":
		helpCommands := callbackHelp()
		discord.ChannelMessageSendComplex(message.ChannelID, helpCommands)
	case "!hello":
		response := fmt.Sprintf("Hello to you too, <@%s>!", message.Author.ID)
		discord.ChannelMessageSend(message.ChannelID, response)
	case "!roll":
		response := CallbackRoll(arguments, message.Author.ID)
		discord.ChannelMessageSend(message.ChannelID, response)
	}
}

func callbackHelp() *discordgo.MessageSend {
	embed := &discordgo.MessageSend{
		Embeds: []*discordgo.MessageEmbed{{
			Type: discordgo.EmbedTypeRich,
			Title: "Bot Commands",
			Description: "List of commands the bot can execute",
			Fields: []*discordgo.MessageEmbedField{
				{
					Name: "!help",
					Value: "Lists out the bot commands.",
					Inline: false,
				},
				{
					Name: "!hello",
					Value: "Say hello to the bot, keep him from getting lonely.",
					Inline: false,
				},
				{
					Name: "!roll",
					Value: "Roll dice, by itself rolls a d20, else you can use dice rolling notation ex: 2d4 or 3d8",
					Inline: false,
				},
			},
		},
	},
	}
	return embed
}