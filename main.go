package main

// @title           CRUD API
// @version         1.0
// @description     Simple CRUD API using Gin + Gorm
// @host
// @BasePath        /api

import (
	"golang123/config"
	"golang123/routes"
	"os"

	_ "golang123/docs"
)

func main() {
	config.ConnectDB()
	router := routes.SetupCrudRouters()
	// Ambil PORT dari environment variable (untuk Render)
	port := os.Getenv("PORT")

	// Kalau jalan di local (tidak ada PORT)
	if port == "" {
		port = "8080"
	}
	router.Run(":" + port)
}