package models

import "time"

type JobStatus string

const (
	StatusPending    JobStatus = "pending"
	StatusProcessing JobStatus = "processing"
	StatusDone       JobStatus = "done"
	StatusFailed     JobStatus = "failed"
)

type Job struct {
	ID          string    `json:"id"`
	YouTubeURL  string    `json:"youtube_url"`
	Status      JobStatus `json:"status"`
	Transcript  string    `json:"transcript,omitempty"`
	Summary     string    `json:"summary,omitempty"`
	Language    string    `json:"language,omitempty"`
	DurationSec int       `json:"duration_sec,omitempty"`
	Error       string    `json:"error,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateJobRequest struct {
	YouTubeURL string `json:"youtube_url" validate:"required,url"`
}

type JobResponse struct {
	Job    *Job   `json:"job"`
	Status string `json:"status"`
}

type SearchRequest struct {
	Query string `json:"q"`
	Limit int    `json:"limit"`
	Page  int    `json:"page"`
}

type SearchResponse struct {
	Results []Job `json:"results"`
	Total   int   `json:"total"`
	Page    int   `json:"page"`
}
