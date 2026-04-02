package main

import (
	"appointment-service/internal/app"
	"log"
)

func main() {
	application := app.NewApp()
	if err := application.Run(":8085"); err != nil {
		log.Fatal(err)
	}
}
