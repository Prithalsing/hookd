package store

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) RegisterWebhook(ctx context.Context, url, eventType string) error {
	_, err := s.pool.Exec(ctx, 
		"INSERT INTO webhooks (url, event_type) VALUES ($1, $2)",
		url, eventType)
	return err
}

func (s *Store) GetWebhooksByEvent(ctx context.Context, eventType string) ([]string, error) {
	rows, err := s.pool.Query(ctx,
		"SELECT url FROM webhooks WHERE event_type = $1",
		eventType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var urls []string
	for rows.Next() {
		var url string
		if err := rows.Scan(&url); err != nil {
			return nil, err
		}
		urls = append(urls, url)
	}
	return urls, rows.Err()
}

func (s *Store) LogDeliveryAttempt(ctx context.Context, eventType, payload string, attempt int, status string, responseCode int, errorMsg string) error {
	_, err := s.pool.Exec(ctx,
		"INSERT INTO delivery_attempts (event_type, payload, attempt, status, response_code, error_message) VALUES ($1, $2, $3, $4, $5, $6)",
		eventType, payload, attempt, status, responseCode, errorMsg)
	return err
}

func (s *Store) LogDeadLetter(ctx context.Context, eventType, payload, errorMsg string) error {
	_, err := s.pool.Exec(ctx,
		"INSERT INTO dead_letters (event_type, payload, error_message) VALUES ($1, $2, $3)",
		eventType, payload, errorMsg)
	return err
}