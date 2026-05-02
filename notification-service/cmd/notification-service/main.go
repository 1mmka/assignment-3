package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/1mmka/ap2/notification-service/internal/subscriber"
	"github.com/nats-io/nats.go"
)

func main() {
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = nats.DefaultURL
	}

	sub, err := subscriber.Connect(natsURL)
	if err != nil {
		log.Fatalf("failed to connect to NATS after retries: %v", err)
	}

	if err := sub.Subscribe(); err != nil {
		log.Fatalf("failed to subscribe: %v", err)
	}

	log.Println("Notification Service is running, waiting for events...")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down Notification Service...")
	sub.Drain()
}
