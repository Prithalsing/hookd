package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Prithalsing/hookd/internal/models"
	"github.com/Prithalsing/hookd/internal/store"
)

type RegisterWebhookRequest struct {
	URL       string `json:"url"`
	EventType string `json:"event_type"`
}

type EventRequest struct {
	EventType string `json:"event_type"`
	Payload   string `json:"payload"`
}

func NewRegisterWebhook(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req RegisterWebhookRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "invalid json", 400)
			return
		}

		err = s.RegisterWebhook(r.Context(), req.URL, req.EventType)
		if err != nil {
			http.Error(w, "could not register", 500)
			return
		}

		fmt.Fprintln(w, "webhook registered")
	}
}

func NewEventHandler(s *store.Store, jobs chan models.DeliveryJob) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req EventRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "could not read body", 400)
			return
		}

		urls, err := s.GetWebhooksByEvent(r.Context(), req.EventType)
		if err != nil {
			http.Error(w, "could not find webhook", 500)
			return
		}

		for _, url := range urls {
			job := models.DeliveryJob{
				EventType: req.EventType,
				URL:       url,
				Payload:   req.Payload,
				Attempt:   1,
			}
			jobs <- job
		}

		fmt.Fprintf(w, "event %s queued for %d webhook(s)\n", req.EventType, len(urls))
	}
}

func NewTestWebhookHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}
}

func NewHealthTestHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	}
}
