package routes

import (
	"services-logger-go/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, userLogHandler *handlers.UserLogHandler) {
	rg := router.Group("/api/v1")
	{
		rg.POST("/logs", userLogHandler.CreateUserLog)
		rg.GET("/logs", userLogHandler.GetAllUserLogs)
		rg.GET("/logs/:user_id", userLogHandler.GetUserLogs)
	}
}
