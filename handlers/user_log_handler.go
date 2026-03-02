package handlers

import (
	"log"
	"net/http"
	"services-logger-go/models"
	"services-logger-go/services"

	"github.com/gin-gonic/gin"
)

type UserLogHandler struct {
	UserLogService *services.UserLogService
}

func NewUserLogHandler(userLogService *services.UserLogService) *UserLogHandler {
	return &UserLogHandler{
		UserLogService: userLogService,
	}
}

func (h *UserLogHandler) CreateUserLog(c *gin.Context) {
	var input models.UserLog

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid data format: " + err.Error()})
		return
	}

	if err := h.UserLogService.CreateUserLog(&input); err != nil {
		log.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save log to database"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Log recorded successfully!"})
}

func (h *UserLogHandler) GetUserLogs(c *gin.Context) {
	userID := c.Param("user_id")

	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	logs, err := h.UserLogService.GetUserLogs(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve log data"})
		return
	}

	if logs == nil {
		logs = []*models.UserLog{}
	}

	c.JSON(http.StatusOK, gin.H{"message": "OK", "datas": logs})
}

func (h *UserLogHandler) GetAllUserLogs(c *gin.Context) {
	logs, err := h.UserLogService.GetAllUserLogs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "OK", "datas": logs})
}
