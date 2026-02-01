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
	State     UserState
	Cities    []string
	Job       string
	Days      string
	MessageID int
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

	tb.showCitySelection(chatID)
}

func (tb *TelegramBot) showCitySelection(chatID int64) {
	session := tb.sessions[chatID]

	text := "🏙️ Select cities for job search:\n\n"
	if len(session.Cities) > 0 {
		text += "✅ Selected: " + strings.Join(session.Cities, ", ") + "\n\n"
	}
	text += "Click cities below:"

	keyboard := tb.buildCityKeyboard(session.Cities)

	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = keyboard
	sent, _ := tb.bot.Send(msg)
	session.MessageID = sent.MessageID
}

func (tb *TelegramBot) buildCityKeyboard(selectedCities []string) tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton

	var row []tgbotapi.InlineKeyboardButton
	for i, city := range availableCities {
		prefix := ""
		if tb.contains(selectedCities, city) {
			prefix = "✅ "
		}

		btn := tgbotapi.NewInlineKeyboardButtonData(prefix+city, "city:"+city)
		row = append(row, btn)

		if (i+1)%2 == 0 || i == len(availableCities)-1 {
			rows = append(rows, row)
			row = []tgbotapi.InlineKeyboardButton{}
		}
	}

	doneBtn := tgbotapi.NewInlineKeyboardButtonData("✅ Done", "city:done")
	rows = append(rows, []tgbotapi.InlineKeyboardButton{doneBtn})

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

func (tb *TelegramBot) showTimeframeSelection(chatID int64) {
	text := "📅 How many days back should we search?"

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("📆 Today", "days:0"),
			tgbotapi.NewInlineKeyboardButtonData("📆 2 Days", "days:1"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("📆 3 Days", "days:2"),
			tgbotapi.NewInlineKeyboardButtonData("📆 Week", "days:3"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("📆 All Jobs", "days:10"),
		),
	)

	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = keyboard
	tb.bot.Send(msg)
}

func (tb *TelegramBot) handleText(message *tgbotapi.Message) {
	chatID := message.Chat.ID
	session, exists := tb.sessions[chatID]

	if !exists {
		tb.sendMessage(chatID, "Please use /start to begin.")
		return
	}

	if session.State == StateAwaitingJob {
		tb.handleJobInput(chatID, message.Text, session)
	} else {
		tb.sendMessage(chatID, "Please use the buttons to make your selection.")
	}
}

func (tb *TelegramBot) handleJobInput(chatID int64, text string, session *UserSession) {
	session.Job = strings.TrimSpace(text)
	session.State = StateAwaitingDays

	tb.showTimeframeSelection(chatID)
}

func (tb *TelegramBot) handleCallbackQuery(query *tgbotapi.CallbackQuery) {
	chatID := query.Message.Chat.ID
	session, exists := tb.sessions[chatID]

	if !exists {
		tb.answerCallback(query.ID, "Session expired. Please /start again.")
		return
	}

	parts := strings.Split(query.Data, ":")
	if len(parts) != 2 {
		tb.answerCallback(query.ID, "Invalid selection")
		return
	}

	action := parts[0]
	value := parts[1]

	switch action {
	case "city":
		tb.handleCityCallback(query, session, value)
	case "days":
		tb.handleDaysCallback(query, session, value)
	}
}

func (tb *TelegramBot) handleCityCallback(query *tgbotapi.CallbackQuery, session *UserSession, city string) {
	chatID := query.Message.Chat.ID

	if city == "done" {
		if len(session.Cities) == 0 {
			tb.answerCallback(query.ID, "Please select at least one city!")
			return
		}

		tb.answerCallback(query.ID, "Cities confirmed!")
		session.State = StateAwaitingJob

		tb.sendMessage(chatID, fmt.Sprintf("✅ Selected cities: %s\n\n💼 Now, what job are you looking for?\n(e.g., Java, Python Developer, Manager)", strings.Join(session.Cities, ", ")))
		return
	}

	if tb.contains(session.Cities, city) {
		session.Cities = tb.remove(session.Cities, city)
		tb.answerCallback(query.ID, "Removed: "+city)
	} else {
		session.Cities = append(session.Cities, city)
		tb.answerCallback(query.ID, "Added: "+city)
	}

	text := "🏙️ Select cities for job search:\n\n"
	if len(session.Cities) > 0 {
		text += "✅ Selected: " + strings.Join(session.Cities, ", ") + "\n\n"
	}
	text += "Click cities below:"

	keyboard := tb.buildCityKeyboard(session.Cities)
	edit := tgbotapi.NewEditMessageText(chatID, query.Message.MessageID, text)
	edit.ReplyMarkup = &keyboard
	tb.bot.Send(edit)
}

func (tb *TelegramBot) handleDaysCallback(query *tgbotapi.CallbackQuery, session *UserSession, days string) {
	chatID := query.Message.Chat.ID

	session.Days = days

	labels := map[string]string{
		"0":  "Today",
		"1":  "Last 2 days",
		"2":  "Last 3 days",
		"3":  "Last week",
		"10": "All jobs",
	}

	tb.answerCallback(query.ID, "Selected: "+labels[days])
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

	tb.sendMessage(chatID, fmt.Sprintf("✅ Page title: %s\n✅ Page URL: %s\n✅ Found %d jobs", result.PageTitle, result.PageURL, len(result.Jobs)))

	if len(result.Jobs) > 0 {
		jobListText := tb.formatJobList(result.Jobs)
		tb.sendMessage(chatID, jobListText)
	} else {
		tb.sendMessage(chatID, "ℹ️ No jobs found with the specified criteria. The page structure might have changed or there are no matching jobs.")
	}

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

func (tb *TelegramBot) formatJobList(jobs []service.JobItem) string {
	if len(jobs) == 0 {
		return "No jobs found."
	}

	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("📋 Job Listings (%d found):\n\n", len(jobs)))

	maxDisplay := 10
	if len(jobs) < maxDisplay {
		maxDisplay = len(jobs)
	}

	for i := 0; i < maxDisplay; i++ {
		job := jobs[i]
		builder.WriteString(fmt.Sprintf("🔹 %d. %s\n", job.Number, job.Title))

		if job.DatePosted != "" {
			builder.WriteString(fmt.Sprintf("   📅 Posted: %s\n", job.DatePosted))
		}

		if job.Link != "" {
			builder.WriteString(fmt.Sprintf("   🔗 %s\n", job.Link))
		}

		builder.WriteString("\n")
	}

	if len(jobs) > maxDisplay {
		builder.WriteString(fmt.Sprintf("... and %d more jobs (see full list in files)\n", len(jobs)-maxDisplay))
	}

	return builder.String()
}

func (tb *TelegramBot) sendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	tb.bot.Send(msg)
}

func (tb *TelegramBot) answerCallback(callbackID, text string) {
	callback := tgbotapi.NewCallback(callbackID, text)
	tb.bot.Request(callback)
}

func (tb *TelegramBot) contains(slice []string, item string) bool {
	for _, s := range slice {
		if strings.EqualFold(s, item) {
			return true
		}
	}
	return false
}

func (tb *TelegramBot) remove(slice []string, item string) []string {
	result := []string{}
	for _, s := range slice {
		if !strings.EqualFold(s, item) {
			result = append(result, s)
		}
	}
	return result
}
