package main

import (
	"log"

	_ "github.com/joho/godotenv/autoload"

	_ "github.com/sronnaim/wargareport-api/docs"
	"github.com/sronnaim/wargareport-api/internal/app"
	"github.com/sronnaim/wargareport-api/internal/config"
)

// @title						WargaReport API
// @version 					1.0
// @description 				WargaReport API Server
// @license.name 				MIT

// @securityDefinitions.apikey	BearerAuth
// @in 							header
// @name 						Authorization

// @BasePath 					/
func main() {
	cfg, err := config.NewConfig()

	if err != nil {
		log.Fatalf("[ERROR] config error: %v", err)
	}

	app.Run(cfg)
}
