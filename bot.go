package main

import (
	"fmt"
	"log"
	"os"

	"arbeitsagentur-parser/service"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type TelegramBot struct {
	bot           *tgbotapi.BotAPI
	parserService *service.ParserService
}

func NewTelegramBot(token string, parserService *service.ParserService) (*TelegramBot, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("failed to create bot: %w", err)
	}

	return &TelegramBot{
		bot:           bot,
		parserService: parserService,
	}, nil
}

func (tb *TelegramBot) Start() {
	log.Printf("Authorized on account %s", tb.bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := tb.bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message != nil {
			tb.handleMessage(update.Message)
		} else if update.CallbackQuery != nil {
			tb.handleCallbackQuery(update.CallbackQuery)
		}
	}
}

func (tb *TelegramBot) handleMessage(message *tgbotapi.Message) {
	if message.IsCommand() {
		tb.handleCommand(message)
	} else if message.Text != "" {
		tb.handleText(message)
	} else if message.Photo != nil {
		tb.handleImage(message)
	}
}

func (tb *TelegramBot) handleCommand(message *tgbotapi.Message) {
	switch message.Command() {
	case "start":
		tb.handleStartCommand(message)
	default:
		tb.sendMessage(message.Chat.ID, "Unknown command. Use /start to begin parsing.")
	}
}

func (tb *TelegramBot) handleStartCommand(message *tgbotapi.Message) {
	tb.sendMessage(message.Chat.ID, "🚀 Starting job search parsing...\n⏳ This will take about 30 seconds...")

	searchURL := "https://www.arbeitsagentur.de/jobsuche/suche?angebotsart=1&was=Java&arbeitsort=Berlin;Magdeburg&veroeffentlichtseit=0"

	result, err := tb.parserService.ParseJobSearchPage(searchURL)
	if err != nil {
		tb.sendMessage(message.Chat.ID, fmt.Sprintf("❌ Error: %v", err))
		return
	}

	tb.sendMessage(message.Chat.ID, fmt.Sprintf("✅ Page title: %s\n✅ Page URL: %s", result.PageTitle, result.PageURL))

	os.WriteFile("page_source.html", []byte(result.HTML), 0644)
	os.WriteFile("page_content.txt", []byte(result.TextContent), 0644)
	os.WriteFile("page_screenshot.png", result.Screenshot, 0644)

	htmlDoc := tgbotapi.NewDocument(message.Chat.ID, tgbotapi.FilePath("page_source.html"))
	htmlDoc.Caption = "Page HTML source"
	tb.bot.Send(htmlDoc)

	txtDoc := tgbotapi.NewDocument(message.Chat.ID, tgbotapi.FilePath("page_content.txt"))
	txtDoc.Caption = "Page text content"
	tb.bot.Send(txtDoc)

	photo := tgbotapi.NewPhoto(message.Chat.ID, tgbotapi.FileBytes{Name: "screenshot.png", Bytes: result.Screenshot})
	photo.Caption = "Page screenshot"
	tb.bot.Send(photo)

	tb.sendMessage(message.Chat.ID, "🎉 Done! Check the files above.")
}

func (tb *TelegramBot) handleText(message *tgbotapi.Message) {
	tb.sendMessage(message.Chat.ID, "Please use /start command to begin parsing.")
}

func (tb *TelegramBot) handleImage(message *tgbotapi.Message) {
	tb.sendMessage(message.Chat.ID, "Image handling not implemented yet.")
}

func (tb *TelegramBot) handleCallbackQuery(query *tgbotapi.CallbackQuery) {
	callback := tgbotapi.NewCallback(query.ID, "Received")
	tb.bot.Request(callback)
}

func (tb *TelegramBot) sendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	tb.bot.Send(msg)
}
