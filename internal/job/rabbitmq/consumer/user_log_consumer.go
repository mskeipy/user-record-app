package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"user-record-app/pkg/job/rabbitmq/consumer"

	"user-record-app/internal/domain/models"
	"user-record-app/internal/services"
	"user-record-app/pkg/logger"
)

type UserLogHandler struct {
	svc *services.UserLogService
}

func NewUserLogHandler(svc *services.UserLogService) *UserLogHandler {
	return &UserLogHandler{svc: svc}
}

func (h *UserLogHandler) Handle(msg []byte) {
	var payload consumer.UserLogsPayload
	if err := json.Unmarshal(msg, &payload); err != nil {
		logger.ErrorLog(err, map[string]interface{}{"message": "failed to parse user logs message"})
		return
	}
	if payload.UserID == "" || payload.Event == "" {
		logger.ErrorLog(errors.New("invalid user logs payload: missing user_id or event"), nil)
		return
	}

	ctx := context.Background()
	if err := h.svc.Create(ctx, models.UserLog{
		UserID:     payload.UserID,
		Event:      payload.Event,
		Data:       payload.Data,
		Timestamps: payload.Timestamps,
	}); err != nil {
		logger.ErrorLog(err, map[string]interface{}{"message": "failed to write user log to dynamodb"})
		return
	}
}
