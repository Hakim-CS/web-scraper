package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Job represents a job posting
type Job struct {
	ID                  primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Title               string             `bson:"title" json:"title"`
	Company             string             `bson:"company" json:"company"`
	Location            string             `bson:"location" json:"location"`
	Description         string             `bson:"description" json:"description"`
	URL                 string             `bson:"url" json:"url"`
	Source              string             `bson:"source" json:"source"` // remotive, stackoverflow, etc.
	PostedAt            time.Time          `bson:"posted_at" json:"posted_at"`
	Salary              string             `bson:"salary,omitempty" json:"salary,omitempty"`
	Tags                []string           `bson:"tags,omitempty" json:"tags,omitempty"`
	CreatedAt           time.Time          `bson:"created_at" json:"created_at"`
	Broadcasted         bool               `bson:"broadcasted" json:"broadcasted"`                   // Whether sent to Telegram
	WhatsAppBroadcasted bool               `bson:"whatsapp_broadcasted" json:"whatsapp_broadcasted"` // Whether sent to WhatsApp
}
