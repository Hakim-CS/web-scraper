package repository

import (
	"context"
	"log"
	"remotejob-scraper/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type JobRepository struct {
	collection *mongo.Collection
}

func NewJobRepository(db *mongo.Database) *JobRepository {
	return &JobRepository{
		collection: db.Collection("jobs"),
	}
}

// SaveJob saves a job to database (only if it doesn't exist)
func (r *JobRepository) SaveJob(job *models.Job) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Check if job already exists by URL
	var existingJob models.Job
	err := r.collection.FindOne(ctx, bson.M{"url": job.URL}).Decode(&existingJob)

	if err == nil {
		// Job already exists
		log.Printf("⚠️  Job already exists: %s", job.Title)
		return nil
	}

	if err != mongo.ErrNoDocuments {
		return err
	}

	// Job doesn't exist, insert it
	job.CreatedAt = time.Now()
	job.Broadcasted = false
	job.WhatsAppBroadcasted = false

	_, err = r.collection.InsertOne(ctx, job)
	if err != nil {
		return err
	}

	log.Printf("✅ Saved new job: %s at %s", job.Title, job.Company)
	return nil
}

// GetUnbroadcastedJobs returns jobs that haven't been sent to Telegram
func (r *JobRepository) GetUnbroadcastedJobs(limit int) ([]models.Job, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"broadcasted": false}
	opts := options.Find().SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var jobs []models.Job
	if err = cursor.All(ctx, &jobs); err != nil {
		return nil, err
	}

	return jobs, nil
}

// MarkAsBroadcasted marks jobs as sent to Telegram
func (r *JobRepository) MarkAsBroadcasted(jobIDs []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for _, id := range jobIDs {
		filter := bson.M{"_id": id}
		update := bson.M{"$set": bson.M{"broadcasted": true}}

		_, err := r.collection.UpdateOne(ctx, filter, update)
		if err != nil {
			log.Printf("Error marking job as broadcasted: %v", err)
		}
	}

	return nil
}

// GetJobCount returns total number of jobs
func (r *JobRepository) GetJobCount() (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return r.collection.CountDocuments(ctx, bson.M{})
}

// GetUnbroadcastedWhatsAppJobs returns jobs that haven't been sent to WhatsApp
func (r *JobRepository) GetUnbroadcastedWhatsAppJobs(limit int) ([]models.Job, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"whatsapp_broadcasted": false}
	opts := options.Find().SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var jobs []models.Job
	if err = cursor.All(ctx, &jobs); err != nil {
		return nil, err
	}

	return jobs, nil
}

// MarkAsWhatsAppBroadcasted marks jobs as sent to WhatsApp
func (r *JobRepository) MarkAsWhatsAppBroadcasted(jobIDs []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for _, id := range jobIDs {
		filter := bson.M{"_id": id}
		update := bson.M{"$set": bson.M{"whatsapp_broadcasted": true}}

		_, err := r.collection.UpdateOne(ctx, filter, update)
		if err != nil {
			log.Printf("Error marking job as WhatsApp broadcasted: %v", err)
		}
	}

	return nil
}
