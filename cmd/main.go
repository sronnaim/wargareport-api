package main

import (
	"log"

	_ "github.com/joho/godotenv/autoload"
	api "github.com/sronnaim/wargareport-api/internal"

	_ "github.com/sronnaim/wargareport-api/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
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
	api, err := api.NewAPI()

	if err != nil {
		log.Fatalf("Error initating API: %s", err.Error())
	}

	api.Handle("GET", "/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api.Run()
}
