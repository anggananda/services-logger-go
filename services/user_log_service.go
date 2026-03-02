package services

import (
	"services-logger-go/models"
	"services-logger-go/repositories"
)

type UserLogService struct {
	UserLogRepository *repositories.UserLogRepository
}

func NewUserLogService(userLogRepository *repositories.UserLogRepository) *UserLogService {
	return &UserLogService{
		UserLogRepository: userLogRepository,
	}
}

func (service *UserLogService) CreateUserLog(userLog *models.UserLog) error {
	return service.UserLogRepository.CreateUserLog(userLog)
}

func (service *UserLogService) GetUserLogs(userID string) ([]*models.UserLog, error) {
	return service.UserLogRepository.GetUserLogs(userID)
}

func (service *UserLogService) GetAllUserLogs() ([]*models.UserLog, error) {
	return service.UserLogRepository.GetAllUserLogs()
}
