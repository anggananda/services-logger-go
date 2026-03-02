package repositories

import (
	"services-logger-go/models"
	"time"

	"github.com/gocql/gocql"
)

type UserLogRepository struct {
	Session *gocql.Session
}

func NewUserLogRepository(session *gocql.Session) *UserLogRepository {
	return &UserLogRepository{
		Session: session,
	}
}

func (repo *UserLogRepository) CreateUserLog(userLog *models.UserLog) error {
	if userLog.ID == (gocql.UUID{}) {
		userLog.ID = gocql.TimeUUID()
	}

	if userLog.CreatedAt.IsZero() {
		userLog.CreatedAt = time.Now()
	}

	query := repo.Session.Query(`
		INSERT INTO toko_online.user_logs (id, user_id, action, created_at)
		VALUES (?, ?, ?, ?)
	`, userLog.ID, userLog.UserID, userLog.Action, userLog.CreatedAt)

	return query.Exec()
}

func (repo *UserLogRepository) GetUserLogs(userID string) ([]*models.UserLog, error) {
	var logs []*models.UserLog
	iter := repo.Session.Query(`
		SELECT id, user_id, action, created_at
		FROM toko_online.user_logs
		WHERE user_id = ?`, userID).Iter()

	var id gocql.UUID
	var uID, action string
	var createdAt time.Time

	for iter.Scan(&id, &uID, &action, &createdAt) {
		logs = append(logs, &models.UserLog{
			ID:        id,
			UserID:    uID,
			Action:    action,
			CreatedAt: createdAt,
		})
	}

	if err := iter.Close(); err != nil {
		return nil, err
	}

	return logs, nil
}

func (repo *UserLogRepository) GetAllUserLogs() ([]*models.UserLog, error) {
	var logs []*models.UserLog
	iter := repo.Session.Query(`
		SELECT id, user_id, action, created_at
		FROM toko_online.user_logs`).Iter()

	var id gocql.UUID
	var uID, action string
	var createdAt time.Time

	for iter.Scan(&id, &uID, &action, &createdAt) {
		logs = append(logs, &models.UserLog{
			ID:        id,
			UserID:    uID,
			Action:    action,
			CreatedAt: createdAt,
		})
	}

	if err := iter.Close(); err != nil {
		return nil, err
	}

	return logs, nil
}
