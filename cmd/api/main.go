package main

import (
	"log"

	_ "github.com/joho/godotenv/autoload"
	api "github.com/sronnaim/wargareport-api/internal"
)

func main() {
	api, err := api.NewAPI()

	if err != nil {
		log.Fatalf("Error initating API: %s", err.Error())
	}

	api.Run()
}
