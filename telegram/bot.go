package telegram

import (
	"fmt"
	"log"
	"remotejob-scraper/models"
	"strconv"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Bot struct {
	api       *tgbotapi.BotAPI
	channelID int64
}

// NewBot creates a new Telegram bot
func NewBot(token string, channelID string) (*Bot, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("failed to create bot: %w", err)
	}

	channelIDInt, err := strconv.ParseInt(channelID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid channel ID: %w", err)
	}

	log.Printf("✅ Telegram bot authorized: @%s", bot.Self.UserName)

	return &Bot{
		api:       bot,
		channelID: channelIDInt,
	}, nil
}

// BroadcastJobs sends jobs to Telegram channel
func (b *Bot) BroadcastJobs(jobs []models.Job) error {
	if len(jobs) == 0 {
		log.Println("ℹ️  No jobs to broadcast")
		return nil
	}

	log.Printf("📤 Broadcasting %d jobs to Telegram...", len(jobs))

	for _, job := range jobs {
		message := b.formatJobMessage(job)

		msg := tgbotapi.NewMessage(b.channelID, message)
		msg.ParseMode = "Markdown"
		msg.DisableWebPagePreview = true

		_, err := b.api.Send(msg)
		if err != nil {
			log.Printf("❌ Failed to send job '%s': %v", job.Title, err)
			continue
		}

		log.Printf("✅ Broadcasted: %s at %s", job.Title, job.Company)
	}

	return nil
}

// formatJobMessage formats a job posting for Telegram
func (b *Bot) formatJobMessage(job models.Job) string {
	message := fmt.Sprintf("*%s*\n", job.Title)
	message += fmt.Sprintf("🏢 *Company:* %s\n", job.Company)
	message += fmt.Sprintf("📍 *Location:* %s\n", job.Location)

	if job.Salary != "" {
		message += fmt.Sprintf("💰 *Salary:* %s\n", job.Salary)
	}

	if len(job.Tags) > 0 {
		message += fmt.Sprintf("🏷 *Tags:* %s\n", formatTags(job.Tags))
	}

	message += fmt.Sprintf("\n[Apply Here](%s)\n", job.URL)
	message += fmt.Sprintf("\n_Source: %s_", job.Source)

	return message
}

// formatTags formats tags for display
func formatTags(tags []string) string {
	if len(tags) == 0 {
		return ""
	}

	result := ""
	for i, tag := range tags {
		if i > 0 {
			result += ", "
		}
		result += tag
		if i >= 4 { // Limit to 5 tags
			break
		}
	}
	return result
}
