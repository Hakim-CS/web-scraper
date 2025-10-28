package scraper

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"remotejob-scraper/models"
	"time"
)

// RemotiveScraper scrapes jobs from Remotive.io API
type RemotiveScraper struct {
	apiURL string
}

// RemotiveJob represents a job from Remotive API
type RemotiveJob struct {
	ID              int      `json:"id"`
	Title           string   `json:"title"`
	CompanyName     string   `json:"company_name"`
	Category        string   `json:"category"`
	JobType         string   `json:"job_type"`
	URL             string   `json:"url"`
	Tags            []string `json:"tags"`
	PublicationDate string   `json:"publication_date"`
	Salary          string   `json:"salary"`
	Description     string   `json:"description"`
}

type RemotiveResponse struct {
	Jobs []RemotiveJob `json:"jobs"`
}

func NewRemotiveScraper() *RemotiveScraper {
	return &RemotiveScraper{
		apiURL: "https://remotive.com/api/remote-jobs",
	}
}

// Scrape fetches jobs from Remotive API
func (s *RemotiveScraper) Scrape() ([]models.Job, error) {
	log.Println("🔍 Scraping Remotive.io...")

	// Add ?category=software-dev to filter for software jobs
	url := fmt.Sprintf("%s?category=software-dev&limit=20", s.apiURL)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch from Remotive: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("remotive API returned status: %d", resp.StatusCode)
	}

	var remotiveResp RemotiveResponse
	if err := json.NewDecoder(resp.Body).Decode(&remotiveResp); err != nil {
		return nil, fmt.Errorf("failed to decode Remotive response: %w", err)
	}

	var jobs []models.Job
	for _, rJob := range remotiveResp.Jobs {
		postedAt, _ := time.Parse("2006-01-02", rJob.PublicationDate)

		job := models.Job{
			Title:       rJob.Title,
			Company:     rJob.CompanyName,
			Location:    "Remote",
			Description: rJob.Description,
			URL:         rJob.URL,
			Source:      "Remotive",
			PostedAt:    postedAt,
			Salary:      rJob.Salary,
			Tags:        rJob.Tags,
		}
		jobs = append(jobs, job)
	}

	log.Printf("✅ Found %d jobs from Remotive", len(jobs))
	return jobs, nil
}
