package main

import (
	"services-logger-go/config"
	"services-logger-go/handlers"
	"services-logger-go/repositories"
	"services-logger-go/routes"
	"services-logger-go/services"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	config.ConnectDB()

	userLogRepo := repositories.NewUserLogRepository(config.Session)
	userLogService := services.NewUserLogService(userLogRepo)
	userLogHandler := handlers.NewUserLogHandler(userLogService)

	routes.SetupRoutes(r, userLogHandler)

	r.Run(":8080")
}
