package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/h/edge-youtube-transcriber/internal/config"
	"github.com/h/edge-youtube-transcriber/internal/storage"
	"github.com/h/edge-youtube-transcriber/internal/transcriber"
	"github.com/h/edge-youtube-transcriber/pkg/models"
)

type Handler struct {
	cfg     *config.Config
	r2      *storage.R2Store
	client  *transcriber.Client
}

func New(cfg *config.Config, r2 *storage.R2Store, client *transcriber.Client) *Handler {
	return &Handler{cfg: cfg, r2: r2, client: client}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)

	r.Route("/api", func(r chi.Router) {
		r.Post("/jobs", h.createJob)
		r.Get("/jobs/{id}", h.getJob)
		r.Get("/jobs/{id}/transcript", h.getTranscript)
		r.Delete("/jobs/{id}", h.deleteJob)
		r.Get("/search", h.search)
	})

	return r
}

func (h *Handler) createJob(w http.ResponseWriter, r *http.Request) {
	var req models.CreateJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	if req.YouTubeURL == "" {
		http.Error(w, `{"error":"youtube_url is required"}`, http.StatusBadRequest)
		return
	}

	job, err := h.client.SubmitJob(r.Context(), &req)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(models.JobResponse{Job: job, Status: "accepted"})
}

func (h *Handler) getJob(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "id")
	job, err := h.client.GetJob(r.Context(), jobID)
	if err != nil {
		http.Error(w, `{"error":"job not found"}`, http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(job)
}

func (h *Handler) getTranscript(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "id")
	job, err := h.r2.GetTranscript(r.Context(), jobID)
	if err != nil {
		http.Error(w, `{"error":"transcript not found"}`, http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(job)
}

func (h *Handler) deleteJob(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "id")
	if err := h.r2.DeleteTranscript(r.Context(), jobID); err != nil {
		http.Error(w, `{"error":"delete failed"}`, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, `{"error":"query parameter q is required"}`, http.StatusBadRequest)
		return
	}
	// TODO: implement full-text search across transcripts in R2/D1
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.SearchResponse{
		Results: []models.Job{},
		Total:   0,
		Page:    1,
	})
}
