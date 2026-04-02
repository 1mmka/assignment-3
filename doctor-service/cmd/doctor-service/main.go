package main

import (
	"doctor-service/internal/app"
	"log"
)

func main() {
	application := app.NewApp()
	if err := application.Run(":8084"); err != nil {
		log.Fatal(err)
	}


}
