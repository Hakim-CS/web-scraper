package whatsapp

import (
	"context"
	"fmt"
	"log"
	"os"
	"remotejob-scraper/models"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	waProto "go.mau.fi/whatsmeow/binary/proto"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
)

type Client struct {
	client   *whatsmeow.Client
	groupJID types.JID
}

// NewClient creates a new WhatsApp client with SQLite storage
func NewClient(groupJID string) (*Client, error) {
	// Setup SQLite database for storing session
	dbLog := waLog.Stdout("Database", "ERROR", true)
	container, err := sqlstore.New(context.Background(), "sqlite3", "file:whatsapp-session.db?_foreign_keys=on", dbLog)
	if err != nil {
		return nil, fmt.Errorf("failed to create session store: %w", err)
	}

	// Get the first device (or create new)
	deviceStore, err := container.GetFirstDevice(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get device: %w", err)
	}

	clientLog := waLog.Stdout("Client", "ERROR", true)
	client := whatsmeow.NewClient(deviceStore, clientLog)

	// If not logged in, show QR code
	if client.Store.ID == nil {
		log.Println("\n🔐 WhatsApp not authenticated. Please scan the QR code:")
		log.Println("📱 Open WhatsApp → Settings → Linked Devices → Link a Device")
		log.Println("")

		qrChan, _ := client.GetQRChannel(context.Background())
		err = client.Connect()
		if err != nil {
			return nil, fmt.Errorf("failed to connect: %w", err)
		}

		log.Println("⏳ Waiting for QR code...")
		for evt := range qrChan {
			if evt.Event == "code" {
				log.Println("\n📷 SCAN THIS QR CODE WITH YOUR WHATSAPP:")
				log.Println("========================================")
				qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
				log.Println("========================================")
				log.Println("✋ Waiting for you to scan the QR code...")
			} else if evt.Event == "success" {
				log.Println("✅ WhatsApp authenticated successfully!")
				break
			} else {
				log.Printf("📱 QR event: %s", evt.Event)
			}
		}
	} else {
		// Already logged in
		err = client.Connect()
		if err != nil {
			return nil, fmt.Errorf("failed to connect: %w", err)
		}
		log.Printf("✅ WhatsApp connected: %s", client.Store.ID.User)
	}

	// Parse group JID
	var gJID types.JID
	if groupJID != "" {
		gJID, err = types.ParseJID(groupJID)
		if err != nil {
			return nil, fmt.Errorf("invalid group JID: %w", err)
		}
		log.Printf("✅ Will broadcast to group: %s", groupJID)
	} else {
		log.Println("⚠️  No group JID configured - will list groups instead")
	}

	return &Client{
		client:   client,
		groupJID: gJID,
	}, nil
}

// ListGroups returns all groups the user is part of
func (c *Client) ListGroups() error {
	// Give WhatsApp a moment to fully connect
	log.Println("⏳ Fetching your WhatsApp groups...")
	time.Sleep(2 * time.Second)

	groups, err := c.client.GetJoinedGroups(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get groups: %w", err)
	}

	if len(groups) == 0 {
		log.Println("ℹ️  You are not part of any WhatsApp groups")
		return nil
	}

	log.Println("\n📱 Your WhatsApp Groups:")
	log.Println("========================================")
	for _, group := range groups {
		groupInfo, err := c.client.GetGroupInfo(context.Background(), group.JID)
		if err != nil {
			log.Printf("- %s (ID: %s)", "Unknown Group", group.JID.String())
			continue
		}
		log.Printf("- %s", groupInfo.Name)
		log.Printf("  ID: %s", group.JID.String())
		log.Printf("  Members: %d\n", len(groupInfo.Participants))
	}
	log.Println("========================================")
	log.Println("💡 Copy the ID of your desired group and add it to .env as WHATSAPP_GROUP_JID")
	log.Println("")

	return nil
}

// BroadcastJobs sends jobs to WhatsApp group
func (c *Client) BroadcastJobs(jobs []models.Job) error {
	if len(jobs) == 0 {
		log.Println("ℹ️  No jobs to broadcast to WhatsApp")
		return nil
	}

	if c.groupJID.String() == "" {
		return fmt.Errorf("no WhatsApp group JID configured")
	}

	log.Printf("📤 Broadcasting %d jobs to WhatsApp...", len(jobs))

	for i, job := range jobs {
		// Limit to 5 jobs per batch to avoid spam detection
		if i >= 5 {
			log.Printf("⚠️  Limiting to 5 jobs per batch to avoid spam detection")
			break
		}

		message := c.formatJobMessage(job)

		_, err := c.client.SendMessage(context.Background(), c.groupJID, &waProto.Message{
			Conversation: proto.String(message),
		})

		if err != nil {
			log.Printf("❌ Failed to send job '%s' to WhatsApp: %v", job.Title, err)
			continue
		}

		log.Printf("✅ Broadcasted to WhatsApp: %s at %s", job.Title, job.Company)

		// Add delay to avoid spam detection (3 seconds between messages)
		if i < len(jobs)-1 && i < 4 {
			time.Sleep(3 * time.Second)
		}
	}

	return nil
}

// formatJobMessage formats a job posting for WhatsApp
func (c *Client) formatJobMessage(job models.Job) string {
	message := fmt.Sprintf("*%s*\n\n", job.Title)
	message += fmt.Sprintf("🏢 *Company:* %s\n", job.Company)
	message += fmt.Sprintf("📍 *Location:* %s\n", job.Location)

	if job.Salary != "" {
		message += fmt.Sprintf("💰 *Salary:* %s\n", job.Salary)
	}

	if len(job.Tags) > 0 {
		message += fmt.Sprintf("🏷 *Tags:* %s\n", formatTags(job.Tags))
	}

	message += fmt.Sprintf("\n🔗 Apply: %s\n", job.URL)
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

// Disconnect closes the WhatsApp connection
func (c *Client) Disconnect() {
	if c.client != nil {
		c.client.Disconnect()
	}
}
