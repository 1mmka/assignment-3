package main

import (
	"log"
	"os"

	"github.com/1mmka/ap2/doctor-service/internal/app"
)

func main() {
	port := os.Getenv("DOCTOR_GRPC_PORT")
	if port == "" {
		port = "50051"
	}

	application := app.NewApp()
	if err := application.Run(port); err != nil {
		log.Fatalf("could not run app: %v", err)
	}
}
