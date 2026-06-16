package main

import (
	"os"

	"github.com/Kariqs/fishing-flies-api/config"
	"github.com/Kariqs/fishing-flies-api/models"
	"github.com/Kariqs/fishing-flies-api/routes"
)

func init() {
	config.LoadEnvVariables()
}

func main() {
	db := config.ConnectToDatabase(os.Getenv("DATABASE_DSN"))

	db.AutoMigrate(&models.Category{}, &models.Fly{})

	r := routes.SetupRouter(db)

	r.Run(":8080")
}
