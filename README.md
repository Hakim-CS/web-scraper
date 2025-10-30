# Remote Job Scraper

A clean, production-ready Go application that scrapes remote job postings and broadcasts them to Telegram and WhatsApp.

## ✨ Features

- 🔍 Scrapes jobs from **Remotive.io** API (reliable and legal)
- 💾 Stores jobs in **MongoDB** (prevents duplicates)
- 📤 Broadcasts new jobs to **Telegram channel**
- 📱 **NEW!** Broadcasts to **WhatsApp groups** (optional)
- ⏰ Runs automatically every 30 minutes
- ✅ Clean error handling
- 📊 Progress logging

## 📁 Project Structure

```
remotejob-scraper/
├── database/          # MongoDB connection
├── models/            # Data models
├── repository/        # Database operations
├── scraper/           # Job scraping logic
├── telegram/          # Telegram bot
├── whatsapp/          # WhatsApp client (NEW!)
├── main.go            # Application entry point
├── .env               # Configuration
├── README.md
└── WHATSAPP_SETUP.md  # WhatsApp setup guide
```

## 🚀 Quick Start

### 1. Prerequisites

- Go 1.20+
- Docker (for MongoDB)
- Telegram Bot Token
- Telegram Channel ID
- **Optional:** WhatsApp account for group broadcasting

### 2. Start MongoDB

```bash
docker start mongodb
```

If container doesn't exist:
```bash
docker run -d --name mongodb -p 27017:27017 mongo:4.4
```

### 3. Configure Environment

Edit `.env` file with your credentials:
```
MONGO_URL=mongodb://localhost:27017
MONGO_DB=jobscraper
TELEGRAM_BOT_TOKEN=your_bot_token_here
TELEGRAM_CHANNEL_ID=your_channel_id_here

# Optional: WhatsApp Integration
WHATSAPP_ENABLED=false
WHATSAPP_GROUP_JID=
```

**Want WhatsApp integration?** See [WHATSAPP_SETUP.md](./WHATSAPP_SETUP.md) for detailed setup guide.

### 4. Run the Application

```bash
go run main.go
```

## 🔧 How It Works

1. **Scraping**: Fetches latest remote jobs from Remotive.io API
2. **Storage**: Saves jobs to MongoDB (skips duplicates based on URL)
3. **Broadcasting**: Sends unbroadcasted jobs to Telegram channel
4. **Loop**: Repeats every 30 minutes

## 📊 Database Schema

```go
type Job struct {
    ID          ObjectID
    Title       string
    Company     string
    Location    string
    Description string
    URL         string      // Unique identifier
    Source      string      // e.g., "Remotive"
    PostedAt    time.Time
    Salary      string
    Tags        []string
    CreatedAt   time.Time
    Broadcasted bool        // Sent to Telegram?
}
```

## 🎯 Why This Approach?

1. **Uses API instead of web scraping** - More reliable, legal, no bot detection
2. **Modern MongoDB driver** - Official go.mongodb.org/mongo-driver
3. **Clean architecture** - Separated concerns (database, scraper, telegram)
4. **Error handling** - Graceful failures, doesn't crash
5. **No duplicates** - Checks URLs before inserting
6. **Production ready** - Logging, graceful shutdown, configurable

## 🔍 Monitoring

The app logs every action:
- ✅ Successful operations
- ❌ Errors
- 📊 Statistics (total jobs, new jobs, etc.)

## 🛑 Stopping the App

Press `Ctrl+C` for graceful shutdown.

## 📝 Notes

- Remotive API doesn't require authentication
- Scrapes only software development jobs
- Respects rate limits (30-minute intervals)
- Can be extended with more scrapers (Stack Overflow, etc.)
