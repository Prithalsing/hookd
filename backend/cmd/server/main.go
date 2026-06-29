package main

import (
	"context"
	"fmt"

	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Prithalsing/hookd/internal/api"
	"github.com/Prithalsing/hookd/internal/models"
	"github.com/Prithalsing/hookd/internal/store"
	"github.com/Prithalsing/hookd/internal/worker"
)

func main() {
	// Use a connection pool instead of a single connection
	pool, err := pgxpool.New(context.Background(), "postgres://postgres:Prithalsing%40123@localhost:5432/postgres?sslmode=disable")
	if err != nil {
		fmt.Println("failed to connect to database:", err)
		return
	}
	defer pool.Close()

	fmt.Println("connected to database")

	// Store uses the pool, not a single connection
	s := store.New(pool)

	jobs := make(chan models.DeliveryJob, 100)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i := 1; i <= 4; i++ {
		go worker.Start(ctx, i, jobs, s)
	}

	fmt.Println("workers started")

	http.HandleFunc("/health", api.NewHealthTestHandler())
	http.HandleFunc("/webhooks/register", api.NewRegisterWebhook(s))
	http.HandleFunc("/events", api.NewEventHandler(s, jobs))
	http.HandleFunc("/test-webhook", api.NewTestWebhookHandler())

	fmt.Println("server started on :8000")
	http.ListenAndServe(":8000", nil)
}
