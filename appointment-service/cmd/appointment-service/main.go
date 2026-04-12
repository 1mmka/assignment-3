package main

import (
	"log"

	"github.com/1mmka/ap2/appointment-service/internal/app"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect to doctor service: %v", err)
	}
	defer conn.Close()

	application := app.NewApp(conn)
	if err := application.Run(":50052"); err != nil {
		log.Fatal(err)
	}
}
