package worker

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Prithalsing/hookd/internal/models"
	"github.com/Prithalsing/hookd/internal/store"
)

// Shared client with optimized transport settings to prevent connection/port exhaustion
var httpClient = &http.Client{
	Timeout: 5 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     90 * time.Second,
	},
}

func backoff(attempt int) time.Duration {
	return time.Duration(1<<uint(attempt-1)) * time.Second
}

func Start(ctx context.Context, id int, jobs chan models.DeliveryJob, s *store.Store) {
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("worker %d: shutting down\n", id)
			return
		case job, ok := <-jobs:
			if !ok {
				return
			}

			req, err := http.NewRequestWithContext(ctx, http.MethodPost, job.URL, nil)
			if err != nil {
				fmt.Printf("worker %d: failed to create request for %s: %v\n", id, job.URL, err)
				continue
			}
			req.Header.Set("Content-Type", "application/json")

			resp, err := httpClient.Do(req)

			success := err == nil && resp.StatusCode >= 200 && resp.StatusCode < 300

			if success {
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				s.LogDeliveryAttempt(ctx, job.EventType, job.Payload, job.Attempt, "delivered", resp.StatusCode, "")

			} else if job.Attempt < 5 {
				if err != nil {
					fmt.Printf("worker %d: failed to deliver %s to %s with error: %v\n", id, job.EventType, job.URL, err)
					s.LogDeliveryAttempt(ctx, job.EventType, job.Payload, job.Attempt, "failed", 0, err.Error())
				} else {
					fmt.Printf("worker %d: failed to deliver %s to %s with status %d\n", id, job.EventType, job.URL, resp.StatusCode)
					io.Copy(io.Discard, resp.Body)
					resp.Body.Close()
					s.LogDeliveryAttempt(ctx, job.EventType, job.Payload, job.Attempt, "failed", resp.StatusCode, "")
				}

				// Respect context cancellation during backoff sleep
				select {
				case <-ctx.Done():
					fmt.Printf("worker %d: shutting down during backoff\n", id)
					return
				case <-time.After(backoff(job.Attempt)):
				}

				job.Attempt++
				jobs <- job
			} else {
				fmt.Printf("worker %d: max retries reached for %s to %s\n", id, job.EventType, job.URL)
				if resp != nil {
					io.Copy(io.Discard, resp.Body)
					resp.Body.Close()
				}
				s.LogDeadLetter(ctx, job.EventType, job.Payload, "Max retries exceeded")
			}
		}
	}
}
