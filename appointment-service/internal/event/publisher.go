package event

import (
	"encoding/json"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

type AppointmentCreatedEvent struct {
	EventType  string `json:"event_type"`
	OccurredAt string `json:"occurred_at"`
	ID         string `json:"id"`
	Title      string `json:"title"`
	DoctorID   string `json:"doctor_id"`
	Status     string `json:"status"`
}

type AppointmentStatusUpdatedEvent struct {
	EventType  string `json:"event_type"`
	OccurredAt string `json:"occurred_at"`
	ID         string `json:"id"`
	OldStatus  string `json:"old_status"`
	NewStatus  string `json:"new_status"`
}

type EventPublisher interface {
	PublishAppointmentCreated(id, title, doctorID, status string)
	PublishAppointmentStatusUpdated(id, oldStatus, newStatus string)
}

type NatsPublisher struct {
	nc *nats.Conn
}

func NewNatsPublisher(nc *nats.Conn) *NatsPublisher {
	return &NatsPublisher{nc: nc}
}

func (p *NatsPublisher) PublishAppointmentCreated(id, title, doctorID, status string) {
	evt := AppointmentCreatedEvent{
		EventType:  "appointments.created",
		OccurredAt: time.Now().UTC().Format(time.RFC3339),
		ID:         id,
		Title:      title,
		DoctorID:   doctorID,
		Status:     status,
	}

	data, err := json.Marshal(evt)
	if err != nil {
		log.Printf("failed to marshal appointment created event: %v", err)
		return
	}

	if err := p.nc.Publish("appointments.created", data); err != nil {
		log.Printf("failed to publish appointment created event: %v", err)
		return
	}

	log.Printf("published appointments.created event for appointment %s", id)
}

func (p *NatsPublisher) PublishAppointmentStatusUpdated(id, oldStatus, newStatus string) {
	evt := AppointmentStatusUpdatedEvent{
		EventType:  "appointments.status_updated",
		OccurredAt: time.Now().UTC().Format(time.RFC3339),
		ID:         id,
		OldStatus:  oldStatus,
		NewStatus:  newStatus,
	}

	data, err := json.Marshal(evt)
	if err != nil {
		log.Printf("failed to marshal status updated event: %v", err)
		return
	}

	if err := p.nc.Publish("appointments.status_updated", data); err != nil {
		log.Printf("failed to publish status updated event: %v", err)
		return
	}

	log.Printf("published appointments.status_updated event for appointment %s", id)
}

type NoopPublisher struct{}

func (p *NoopPublisher) PublishAppointmentCreated(id, title, doctorID, status string) {
	log.Printf("WARNING: event not published (no broker connection) for appointment %s", id)
}

func (p *NoopPublisher) PublishAppointmentStatusUpdated(id, oldStatus, newStatus string) {
	log.Printf("WARNING: event not published (no broker connection) for appointment %s", id)
}
