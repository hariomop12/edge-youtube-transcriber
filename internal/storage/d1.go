package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/h/edge-youtube-transcriber/pkg/models"
)

func NewD1Store(workerAPIURL, workerAPIToken string) *D1Store {
	return &D1Store{
		workerAPIURL:   workerAPIURL,
		workerAPIToken: workerAPIToken,
	}
}

func (d *D1Store) CreateJob(ctx context.Context, job *models.Job) error {
	body, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		d.workerAPIURL+"/api/d1/jobs", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if d.workerAPIToken != "" {
		req.Header.Set("Authorization", "Bearer "+d.workerAPIToken)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("d1 create failed: %s", string(respBody))
	}
	return nil
}

func (d *D1Store) UpdateJobStatus(ctx context.Context, jobID string, status models.JobStatus, errMsg string) error {
	payload := map[string]string{
		"id":     jobID,
		"status": string(status),
		"error":  errMsg,
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPut,
		d.workerAPIURL+"/api/d1/jobs/"+jobID, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if d.workerAPIToken != "" {
		req.Header.Set("Authorization", "Bearer "+d.workerAPIToken)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (d *D1Store) GetJob(ctx context.Context, jobID string) (*JobRow, error) {
	url := fmt.Sprintf("%s/api/d1/jobs/%s", d.workerAPIURL, jobID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if d.workerAPIToken != "" {
		req.Header.Set("Authorization", "Bearer "+d.workerAPIToken)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}

	var row JobRow
	if err := json.NewDecoder(resp.Body).Decode(&row); err != nil {
		return nil, err
	}
	return &row, nil
}

func (d *D1Store) ListJobs(ctx context.Context, limit, offset int) ([]JobRow, error) {
	url := fmt.Sprintf("%s/api/d1/jobs?limit=%d&offset=%d", d.workerAPIURL, limit, offset)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if d.workerAPIToken != "" {
		req.Header.Set("Authorization", "Bearer "+d.workerAPIToken)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var rows []JobRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func (d *D1Store) SearchTranscripts(ctx context.Context, query string, limit, offset int) ([]JobRow, error) {
	url := fmt.Sprintf("%s/api/d1/search?q=%s&limit=%d&offset=%d",
		d.workerAPIURL, query, limit, offset)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if d.workerAPIToken != "" {
		req.Header.Set("Authorization", "Bearer "+d.workerAPIToken)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var rows []JobRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func init() {
	// ensure http.DefaultClient has a reasonable timeout
	http.DefaultClient.Timeout = 30 * time.Second
}
