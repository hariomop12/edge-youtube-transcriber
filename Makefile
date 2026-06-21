.PHONY: all server worker deps tidy lint run dev clean

all: tidy server

server:
	go build -o bin/server ./cmd/server

worker:
	cd worker && npm install && wrangler deploy

deps:
	go mod download
	cd worker && npm install

tidy:
	go mod tidy

lint:
	go vet ./...
	cd worker && npm run lint 2>/dev/null || true

run:
	go run ./cmd/server

dev:
	cd worker && wrangler dev &

clean:
	rm -rf bin/
	go clean -cache

db:migrate:
	cd worker && wrangler d1 migrations apply transcriber-db

db:create:
	cd worker && wrangler d1 create transcriber-db
