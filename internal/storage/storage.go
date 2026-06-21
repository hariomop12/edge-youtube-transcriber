package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	appconfig "github.com/h/edge-youtube-transcriber/internal/config"
	"github.com/h/edge-youtube-transcriber/pkg/models"
)

type R2Store struct {
	client *s3.Client
	bucket string
}

func NewR2Store(cfg *appconfig.Config) (*R2Store, error) {
	r2Resolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, opts ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL:               cfg.R2Endpoint,
			HostnameImmutable: true,
			SigningRegion:     "auto",
		}, nil
	})

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(),
		awsconfig.WithEndpointResolverWithOptions(r2Resolver),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			cfg.R2AccessKey, cfg.R2SecretKey, "",
		)),
	)
	if err != nil {
		return nil, fmt.Errorf("aws config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg)
	return &R2Store{client: client, bucket: cfg.R2BucketName}, nil
}

func (s *R2Store) SaveTranscript(ctx context.Context, jobID string, data []byte) error {
	key := fmt.Sprintf("transcripts/%s.json", jobID)
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      &s.bucket,
		Key:         &key,
		Body:        bytes.NewReader(data),
		ContentType: aws.String("application/json"),
	})
	return err
}

func (s *R2Store) GetTranscript(ctx context.Context, jobID string) (*models.Job, error) {
	key := fmt.Sprintf("transcripts/%s.json", jobID)
	resp, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: &s.bucket,
		Key:    &key,
	})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var job models.Job
	if err := json.NewDecoder(resp.Body).Decode(&job); err != nil {
		return nil, err
	}
	return &job, nil
}

func (s *R2Store) DeleteTranscript(ctx context.Context, jobID string) error {
	key := fmt.Sprintf("transcripts/%s.json", jobID)
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: &s.bucket,
		Key:    &key,
	})
	return err
}

type D1Store struct {
	// D1 client binding would go here when using Cloudflare API directly
	// For the Go backend, we query D1 via the Worker's REST bridge
	workerAPIURL   string
	workerAPIToken string
}

type JobRow struct {
	ID          string    `json:"id"`
	YouTubeURL  string    `json:"youtube_url"`
	Status      string    `json:"status"`
	Language    string    `json:"language"`
	DurationSec int       `json:"duration_sec"`
	Error       string    `json:"error"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
