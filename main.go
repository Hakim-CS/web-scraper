package main

import (
	"log"
	"os"
	"os/signal"
	"remotejob-scraper/database"
	"remotejob-scraper/repository"
	"remotejob-scraper/scraper"
	"remotejob-scraper/telegram"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file:", err)
	}

	// Connect to MongoDB
	mongoURL := os.Getenv("MONGO_URL")
	mongoDB := os.Getenv("MONGO_DB")

	db, err := database.Connect(mongoURL, mongoDB)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer db.Close()

	// Initialize repository
	jobRepo := repository.NewJobRepository(db.DB)

	// Initialize Telegram bot
	telegramToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	channelID := os.Getenv("TELEGRAM_CHANNEL_ID")

	bot, err := telegram.NewBot(telegramToken, channelID)
	if err != nil {
		log.Fatal("Failed to initialize Telegram bot:", err)
	}

	// Initialize scrapers
	remotiveScraper := scraper.NewRemotiveScraper()

	log.Println("🚀 Remote Job Scraper started!")
	log.Println("📊 Press Ctrl+C to stop")

	// Create a ticker for periodic scraping (every 30 minutes)
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()

	// Run immediately on start
	runScrapeAndBroadcast(remotiveScraper, jobRepo, bot)

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Main loop
	for {
		select {
		case <-ticker.C:
			runScrapeAndBroadcast(remotiveScraper, jobRepo, bot)
		case <-sigChan:
			log.Println("\n👋 Shutting down gracefully...")
			return
		}
	}
}

func runScrapeAndBroadcast(scraperInstance *scraper.RemotiveScraper, jobRepo *repository.JobRepository, bot *telegram.Bot) {
	log.Println("\n==================================================")
	log.Println("🔄 Starting scrape cycle...")
	log.Println("==================================================")

	// 1. Scrape jobs
	jobs, err := scraperInstance.Scrape()
	if err != nil {
		log.Printf("❌ Scraping error: %v", err)
		return
	}

	// 2. Save jobs to database
	savedCount := 0
	for _, job := range jobs {
		if err := jobRepo.SaveJob(&job); err != nil {
			log.Printf("❌ Error saving job: %v", err)
		} else {
			savedCount++
		}
	}

	log.Printf("💾 Saved %d new jobs to database", savedCount)

	// 3. Get unbroadcasted jobs and send to Telegram
	unbroadcastedJobs, err := jobRepo.GetUnbroadcastedJobs(10)
	if err != nil {
		log.Printf("❌ Error fetching unbroadcasted jobs: %v", err)
		return
	}

	if len(unbroadcastedJobs) > 0 {
		if err := bot.BroadcastJobs(unbroadcastedJobs); err != nil {
			log.Printf("❌ Broadcasting error: %v", err)
		} else {
			// Mark jobs as broadcasted
			var jobIDs []string
			for _, job := range unbroadcastedJobs {
				jobIDs = append(jobIDs, job.ID.Hex())
			}
			jobRepo.MarkAsBroadcasted(jobIDs)
		}
	}

	// 4. Print statistics
	totalJobs, _ := jobRepo.GetJobCount()
	log.Printf("\n📈 Total jobs in database: %d", totalJobs)
	log.Println("==================================================")
	log.Printf("⏰ Next scrape in 30 minutes...\n")
}
