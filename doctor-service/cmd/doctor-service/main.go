package main

import (
	"log"

	"github.com/1mmka/ap2/doctor-service/internal/app"
)

func main() {
	application := app.NewApp()
	if err := application.Run("50051"); err != nil {
		log.Fatalf("could not run ap2: %v", err)
	}
}
