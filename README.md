# Edge YouTube Transcriber

> Transcribe YouTube videos at the edge — no servers, no queues, just Cloudflare Workers AI (Whisper) + R2 + Go backend.

## Architecture

```
User → YouTube URL
       ↓
  [Cloudflare Worker]  ← fetches audio via yt-dlp (on Workers with Wasm/Python)
       ↓
  [Workers AI Whisper] ← transcribes audio chunks
       ↓
  [R2 Bucket]          ← stores transcript + metadata JSON
       ↓
  [Go API Server]      ← manages jobs, serves transcripts, generates summaries
       ↓
  [D1 Database]        ← job status, user quota, analytics
       ↓
  [Go CLI]             ← admin: manage jobs, export data, config
```

## Stack

| Layer         | Technology                      |
|---------------|---------------------------------|
| Edge Runtime  | Cloudflare Workers              |
| AI            | Workers AI (Whisper)            |
| Storage       | R2 (S3-compatible)              |
| Database      | D1 (SQLite at edge)             |
| Backend API   | Go (Chi router)                 |
| CLI           | Go (Cobra)                      |
| Auth          | Cloudflare API Tokens / JWT     |

## Features

- [x] Submit YouTube URL → async transcription job
- [x] Edge-based audio extraction via Workers
- [x] AI-powered speech-to-text (Whisper)
- [x] Transcript stored in R2, metadata in D1
- [x] Search across transcripts
- [x] CLI for admin operations
- [ ] Multi-language support
- [ ] AI summary generation
- [ ] Timestamped chapters

## Project Structure

```
edge-youtube-transcriber/
├── cmd/
│   └── server/         # Go API server entry point
├── internal/
│   ├── api/            # HTTP handlers
│   ├── transcriber/    # Worker API client + job logic
│   ├── storage/        # R2 + D1 interaction
│   └── config/         # Env-based config
├── pkg/
│   └── models/         # Shared data types
├── worker/
│   └── src/            # Cloudflare Worker source
├── Makefile
├── go.mod
└── README.md
```

## Quick Start

```bash
# Prerequisites
go install golang.org/x/tools/cmd/goimports@latest
npm install -g wrangler

# Clone & run
git clone ...
cd edge-youtube-transcriber

# Go server
cp .env.example .env
go run ./cmd/server

# Worker
cd worker
wrangler dev
```

## API Endpoints

| Method | Path              | Description              |
|--------|-------------------|--------------------------|
| POST   | /api/jobs         | Submit transcription job |
| GET    | /api/jobs/:id     | Get job status           |
| GET    | /api/jobs/:id/transcript | Get transcript   |
| GET    | /api/search?q=    | Search transcripts       |
| DELETE | /api/jobs/:id     | Delete job + data        |

## License

MIT
