package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/h/edge-youtube-transcriber/internal/api"
	"github.com/h/edge-youtube-transcriber/internal/config"
	"github.com/h/edge-youtube-transcriber/internal/storage"
	"github.com/h/edge-youtube-transcriber/internal/transcriber"
)

func main() {
	cfg := config.Load()

	r2Store, err := storage.NewR2Store(cfg)
	if err != nil {
		log.Fatalf("failed to init R2 store: %v", err)
	}

	tClient := transcriber.New(cfg)
	handler := api.New(cfg, r2Store, tClient)

	router := handler.Routes()

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.Port),
		Handler: router,
	}

	go func() {
		log.Printf("server starting on :%s (%s)", cfg.Port, cfg.Environment)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down...")
}
