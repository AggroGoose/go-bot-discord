package main

import (
	"discord-weather-bot/bot"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file", err)
	}

	botToken := os.Getenv("BOT_TOKEN")
	

	bot.BotToken = botToken
	bot.Run()
}