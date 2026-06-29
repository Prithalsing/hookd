package models

type DeliveryJob struct {
	WebhookID int
	EventType string
	URL       string
	Payload   string
	Attempt   int
}
