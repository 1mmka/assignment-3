package event

import (
	"encoding/json"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

type DoctorCreatedEvent struct {
	EventType      string `json:"event_type"`
	OccurredAt     string `json:"occurred_at"`
	ID             string `json:"id"`
	FullName       string `json:"full_name"`
	Specialization string `json:"specialization"`
	Email          string `json:"email"`
}

type EventPublisher interface {
	PublishDoctorCreated(id, fullName, specialization, email string)
}

type NatsPublisher struct {
	nc *nats.Conn
}

func NewNatsPublisher(nc *nats.Conn) *NatsPublisher {
	return &NatsPublisher{nc: nc}
}

func (p *NatsPublisher) PublishDoctorCreated(id, fullName, specialization, email string) {
	evt := DoctorCreatedEvent{
		EventType:      "doctors.created",
		OccurredAt:     time.Now().UTC().Format(time.RFC3339),
		ID:             id,
		FullName:       fullName,
		Specialization: specialization,
		Email:          email,
	}

	data, err := json.Marshal(evt)
	if err != nil {
		log.Printf("failed to marshal doctor event: %v", err)
		return
	}

	if err := p.nc.Publish("doctors.created", data); err != nil {
		log.Printf("failed to publish doctor event: %v", err)
		return
	}

	log.Printf("published doctors.created event for doctor %s", id)
}

type NoopPublisher struct{}

func (p *NoopPublisher) PublishDoctorCreated(id, fullName, specialization, email string) {
	log.Printf("WARNING: event not published (no broker connection) for doctor %s", id)
}
