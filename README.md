# Arbeitsagentur Job Parser - Telegram Bot

A Telegram bot that parses job listings from the German Federal Employment Agency (Bundesagentur für Arbeit) and delivers results directly to users.

## Features

- 🤖 **Telegram Bot Interface**: Easy-to-use bot that responds to commands
- 🔍 **Job Search**: Searches for jobs on arbeitsagentur.de
- 📊 **Real-time Parsing**: Uses headless Chrome to fetch live job data
- 📄 **HTML Reports**: Generates beautiful HTML reports with all job listings
- 💬 **Instant Notifications**: Sends job summaries directly to Telegram

## Prerequisites

- Go 1.21 or higher
- Chrome/Chromium browser installed (for headless browsing)
- Telegram Bot Token (get it from [@BotFather](https://t.me/botfather))

## Installation

1. Clone the repository:
```bash
git clone <your-repo-url>
cd Agentur_für_Arbeit_parser
```

2. Install dependencies:
```bash
go mod download
```

3. Set up your Telegram Bot Token:

**Windows (PowerShell):**
```powershell
$env:TELEGRAM_BOT_TOKEN="your_bot_token_here"
```

**Windows (CMD):**
```cmd
set TELEGRAM_BOT_TOKEN=your_bot_token_here
```

**Linux/Mac:**
```bash
export TELEGRAM_BOT_TOKEN="your_bot_token_here"
```

## Getting a Telegram Bot Token

1. Open Telegram and search for [@BotFather](https://t.me/botfather)
2. Send `/newbot` command
3. Follow the instructions to create your bot
4. Copy the token provided by BotFather
5. Set it as an environment variable (see above)

## Usage

1. Start the bot:
```bash
go run main.go
```

2. Open Telegram and find your bot
3. Send `/start` command to begin the interactive setup
4. The bot will guide you through with **inline keyboard buttons**:
   - **Step 1**: Click cities from the button list (multiple selections allowed, click "✅ Done" when finished)
   - **Step 2**: Type your job search term (e.g., Java, Python Developer, Manager)
   - **Step 3**: Click a timeframe button (Today, 2 Days, 3 Days, Week, or All Jobs)
5. The bot will:
   - Parse the Arbeitsagentur website with your filters
   - Send you page title and URL
   - Send you two files:
     - `page_source.html` - Complete HTML source
     - `page_content.txt` - Extracted text content

## Configuration

The bot uses an interactive button-based interface to collect search parameters:
- **Cities**: Click buttons to select/deselect from 20+ German cities. Selected cities show with ✅
- **Job Search Term**: Type any job title or keyword
- **Time Range**: Click button for desired timeframe (Today, 2 Days, 3 Days, Week, All Jobs)

Available cities:
Berlin, Hamburg, München, Köln, Frankfurt, Stuttgart, Düsseldorf, Dortmund, Essen, Leipzig, Bremen, Dresden, Hannover, Nürnberg, Duisburg, Magdeburg, Karlsruhe, Mannheim, Wiesbaden, Bonn

## Commands

- `/start` - Begin interactive job search with button interface

## Features

- 🎯 **Inline Keyboard Buttons**: Easy city selection with visual feedback
- ✅ **Multi-Select**: Choose multiple cities, toggle selections
- 📅 **Quick Timeframe**: One-click date range selection
- 💬 **Simple Job Input**: Just type what you're looking for
- 📊 **Real-time Updates**: Buttons update as you make selections

## Output

The bot provides the following output:

1. **Status Messages**: 
   - Page title and URL
   - Parsing progress updates

2. **Files**:
   - `page_source.html` - Complete HTML source of the page
   - `page_content.txt` - Extracted text content

## Architecture

The application follows a clean architecture with separation of concerns:

- **Service Layer** (`service/service.go`): Core parsing logic using `chromedp` for browser automation
- **Bot Handler** (`bot.go`): Telegram bot interface with conversational state machine
- **Main** (`main.go`): Application entry point with dependency injection
- **State Management**: User sessions track conversation state (awaiting cities, job, or days)
- **Principles**: KISS, DRY, and Dependency Injection

## Troubleshooting

### Bot doesn't respond
- Check if `TELEGRAM_BOT_TOKEN` is set correctly
- Verify the bot is running (`go run main.go`)
- Check bot logs for errors

### Parsing fails
- Ensure Chrome/Chromium is installed
- Check your internet connection
- The arbeitsagentur.de website might be temporarily unavailable

### No jobs found
- The search criteria might be too specific
- Try different search terms or locations
- Check if there are actually jobs available on arbeitsagentur.de

## Development

### Project Structure
```
.
├── main.go                 # Application entry point
├── bot.go                  # Telegram bot handler
├── service/
│   └── service.go          # Parser service (core logic)
├── go.mod                  # Go module dependencies
├── go.sum                  # Dependency checksums
├── .env.example            # Environment variables template
└── README.md               # This file
```

### Key Components

**Service Layer** (`service/service.go`):
- `ParserService`: Manages browser automation and parsing
- `ParseJobSearchPage()`: Executes page parsing and returns structured results

**Bot Handler** (`bot.go`):
- `TelegramBot`: Manages bot interactions with session-based state machine
- `UserSession`: Tracks user's conversation state and collected preferences
- `handleCommand()`: Routes bot commands
- `handleText()`: Routes text input (only for job search term)
- `handleCallbackQuery()`: Routes button clicks (cities and timeframe)
- `buildCityKeyboard()`: Creates inline keyboard with city buttons
- `showCitySelection()`: Displays city selection with current selections
- `showTimeframeSelection()`: Displays timeframe buttons
- `handleCityCallback()`: Handles city button clicks (add/remove/done)
- `handleDaysCallback()`: Handles timeframe button clicks
- `startParsing()`: Builds search URL and triggers parsing via service layer

**Main** (`main.go`):
- Initializes service and bot using dependency injection
- Manages application lifecycle

## License

This project is for educational and personal use. Please respect the terms of service of arbeitsagentur.de.

## Contributing

Feel free to submit issues or pull requests to improve the bot!

## Future Enhancements

- [ ] Custom search parameters via bot commands
- [ ] Multiple search profiles
- [ ] Job filtering options
- [ ] Scheduled automatic searches
- [ ] Database storage of job listings
- [ ] Job alerts for specific criteria
