package subscriber

import (
	"encoding/json"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

type Subscriber struct {
	nc *nats.Conn
}

func Connect(natsURL string) (*Subscriber, error) {
	maxRetries := 5
	delay := time.Second

	var nc *nats.Conn
	var err error

	for i := 0; i < maxRetries; i++ {
		nc, err = nats.Connect(natsURL)
		if err == nil {
			log.Println("connected to NATS")
			return &Subscriber{nc: nc}, nil
		}
		log.Printf("failed to connect to NATS (attempt %d/%d): %v — retrying in %s", i+1, maxRetries, err, delay)
		time.Sleep(delay)
		delay *= 2
	}

	return nil, err
}

func (s *Subscriber) Subscribe() error {
	subjects := []string{
		"doctors.created",
		"appointments.created",
		"appointments.status_updated",
	}

	for _, subject := range subjects {
		subj := subject
		_, err := s.nc.Subscribe(subj, func(msg *nats.Msg) {
			s.handleMessage(subj, msg.Data)
		})
		if err != nil {
			return err
		}
		log.Printf("subscribed to %s", subj)
	}

	return nil
}

func (s *Subscriber) handleMessage(subject string, data []byte) {
	var event map[string]interface{}
	if err := json.Unmarshal(data, &event); err != nil {
		log.Printf(`{"error":"failed to deserialize message","subject":"%s","raw":"%s"}`, subject, string(data))
		return
	}

	logEntry := map[string]interface{}{
		"time":    time.Now().UTC().Format(time.RFC3339),
		"subject": subject,
		"event":   event,
	}

	out, err := json.Marshal(logEntry)
	if err != nil {
		log.Printf(`{"error":"failed to marshal log entry","subject":"%s"}`, subject)
		return
	}

	log.Println(string(out))
}

func (s *Subscriber) Drain() {
	if err := s.nc.Drain(); err != nil {
		log.Printf("error draining NATS connection: %v", err)
	}
	log.Println("NATS connection drained, shutting down")
}
