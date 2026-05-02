package main

import (
	"log"
	"os"

	"github.com/1mmka/ap2/appointment-service/internal/app"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	doctorAddr := os.Getenv("DOCTOR_SERVICE_ADDR")
	if doctorAddr == "" {
		doctorAddr = "localhost:50051"
	}

	conn, err := grpc.NewClient(doctorAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect to doctor service: %v", err)
	}
	defer conn.Close()

	port := os.Getenv("APPOINTMENT_GRPC_PORT")
	if port == "" {
		port = ":50052"
	}

	application := app.NewApp(conn)
	if err := application.Run(port); err != nil {
		log.Fatal(err)
	}
}
