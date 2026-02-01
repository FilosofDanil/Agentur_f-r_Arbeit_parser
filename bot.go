package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"arbeitsagentur-parser/service"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type UserState int

const (
	StateNone UserState = iota
	StateAwaitingCities
	StateAwaitingJob
	StateAwaitingDays
)

type UserSession struct {
	State  UserState
	Cities []string
	Job    string
	Days   string
}

type TelegramBot struct {
	bot           *tgbotapi.BotAPI
	parserService *service.ParserService
	sessions      map[int64]*UserSession
}

var availableCities = []string{
	"Berlin", "Hamburg", "München", "Köln", "Frankfurt",
	"Stuttgart", "Düsseldorf", "Dortmund", "Essen", "Leipzig",
	"Bremen", "Dresden", "Hannover", "Nürnberg", "Duisburg",
	"Magdeburg", "Karlsruhe", "Mannheim", "Wiesbaden", "Bonn",
}

func NewTelegramBot(token string, parserService *service.ParserService) (*TelegramBot, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("failed to create bot: %w", err)
	}

	return &TelegramBot{
		bot:           bot,
		parserService: parserService,
		sessions:      make(map[int64]*UserSession),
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
	}
}

func (tb *TelegramBot) handleCommand(message *tgbotapi.Message) {
	switch message.Command() {
	case "start":
		tb.handleStartCommand(message)
	default:
		tb.sendMessage(message.Chat.ID, "Unknown command. Use /start to begin.")
	}
}

func (tb *TelegramBot) handleStartCommand(message *tgbotapi.Message) {
	chatID := message.Chat.ID
	tb.sessions[chatID] = &UserSession{
		State:  StateAwaitingCities,
		Cities: []string{},
	}

	tb.sendMessage(chatID, "Welcome! Let's set up your job search.\n\nPlease select cities where you want to search for jobs.\nType city names separated by commas, or type 'done' when finished.\n\nAvailable cities:\n"+strings.Join(availableCities, ", "))
}

func (tb *TelegramBot) handleText(message *tgbotapi.Message) {
	chatID := message.Chat.ID
	session, exists := tb.sessions[chatID]

	if !exists {
		tb.sendMessage(chatID, "Please use /start to begin.")
		return
	}

	switch session.State {
	case StateAwaitingCities:
		tb.handleCitiesInput(chatID, message.Text, session)
	case StateAwaitingJob:
		tb.handleJobInput(chatID, message.Text, session)
	case StateAwaitingDays:
		tb.handleDaysInput(chatID, message.Text, session)
	}
}

func (tb *TelegramBot) handleCitiesInput(chatID int64, text string, session *UserSession) {
	text = strings.TrimSpace(text)

	if strings.ToLower(text) == "done" {
		if len(session.Cities) == 0 {
			tb.sendMessage(chatID, "Please add at least one city before proceeding.")
			return
		}
		session.State = StateAwaitingJob
		tb.sendMessage(chatID, fmt.Sprintf("Selected cities: %s\n\nNow, what job are you looking for? (e.g., Java, Python, Manager)", strings.Join(session.Cities, ", ")))
		return
	}

	cities := strings.Split(text, ",")
	for _, city := range cities {
		city = strings.TrimSpace(city)
		if city != "" && tb.isCityValid(city) {
			if !tb.contains(session.Cities, city) {
				session.Cities = append(session.Cities, city)
			}
		}
	}

	if len(session.Cities) > 0 {
		tb.sendMessage(chatID, fmt.Sprintf("Added cities: %s\n\nAdd more cities or type 'done' to continue.", strings.Join(session.Cities, ", ")))
	} else {
		tb.sendMessage(chatID, "No valid cities found. Please check the list and try again.")
	}
}

func (tb *TelegramBot) handleJobInput(chatID int64, text string, session *UserSession) {
	session.Job = strings.TrimSpace(text)
	session.State = StateAwaitingDays

	tb.sendMessage(chatID, "Great! How many days back should we search?\nOptions:\n0 - Today\n1 - Last 2 days\n2 - Last 3 days\n3 - Last week\n10 - All jobs")
}

func (tb *TelegramBot) handleDaysInput(chatID int64, text string, session *UserSession) {
	text = strings.TrimSpace(text)

	validDays := map[string]bool{"0": true, "1": true, "2": true, "3": true, "10": true}
	if !validDays[text] {
		tb.sendMessage(chatID, "Invalid option. Please choose: 0, 1, 2, 3, or 10")
		return
	}

	session.Days = text
	tb.startParsing(chatID, session)
}

func (tb *TelegramBot) startParsing(chatID int64, session *UserSession) {
	tb.sendMessage(chatID, "🚀 Starting job search...\n⏳ This will take about 30 seconds...")

	citiesParam := strings.Join(session.Cities, ";")
	searchURL := fmt.Sprintf(
		"https://www.arbeitsagentur.de/jobsuche/suche?angebotsart=1&was=%s&arbeitsort=%s&veroeffentlichtseit=%s",
		session.Job,
		citiesParam,
		session.Days,
	)

	result, err := tb.parserService.ParseJobSearchPage(searchURL)
	if err != nil {
		tb.sendMessage(chatID, fmt.Sprintf("❌ Error: %v", err))
		delete(tb.sessions, chatID)
		return
	}

	tb.sendMessage(chatID, fmt.Sprintf("✅ Page title: %s\n✅ Page URL: %s", result.PageTitle, result.PageURL))

	os.WriteFile("page_source.html", []byte(result.HTML), 0644)
	os.WriteFile("page_content.txt", []byte(result.TextContent), 0644)

	htmlDoc := tgbotapi.NewDocument(chatID, tgbotapi.FilePath("page_source.html"))
	htmlDoc.Caption = "Page HTML source"
	tb.bot.Send(htmlDoc)

	txtDoc := tgbotapi.NewDocument(chatID, tgbotapi.FilePath("page_content.txt"))
	txtDoc.Caption = "Page text content"
	tb.bot.Send(txtDoc)

	tb.sendMessage(chatID, "🎉 Done! Check the files above.")

	delete(tb.sessions, chatID)
}

func (tb *TelegramBot) handleCallbackQuery(query *tgbotapi.CallbackQuery) {
	callback := tgbotapi.NewCallback(query.ID, "Received")
	tb.bot.Request(callback)
}

func (tb *TelegramBot) sendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	tb.bot.Send(msg)
}

func (tb *TelegramBot) isCityValid(city string) bool {
	for _, validCity := range availableCities {
		if strings.EqualFold(city, validCity) {
			return true
		}
	}
	return false
}

func (tb *TelegramBot) contains(slice []string, item string) bool {
	for _, s := range slice {
		if strings.EqualFold(s, item) {
			return true
		}
	}
	return false
}
