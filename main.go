package main

import (
	"fmt"
	"log"
	"os"

	"arbeitsagentur-parser/service"
)

func main() {
	fmt.Println("╔══════════════════════════════════════════════════════════╗")
	fmt.Println("║     Arbeitsagentur Page Parser - Telegram Bot           ║")
	fmt.Println("╚══════════════════════════════════════════════════════════╝")
	fmt.Println()

	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("❌ TELEGRAM_BOT_TOKEN environment variable is not set")
	}

	parserService, err := service.NewParserService()
	if err != nil {
		log.Fatalf("❌ Failed to initialize parser service: %v", err)
	}

	fmt.Println("✅ Parser service initialized")

	bot, err := NewTelegramBot(token, parserService)
	if err != nil {
		log.Fatalf("❌ Failed to initialize bot: %v", err)
	}

	fmt.Println("✅ Telegram bot initialized")
	fmt.Println("🚀 Bot is running...")

	bot.Start()
}
