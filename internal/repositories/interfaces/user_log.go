package interfaces

import (
	"context"
	"user-record-app/internal/api/dto/request"
	"user-record-app/internal/domain/models"
)

type UserLog interface {
	ListByUser(ctx context.Context, userID string, opts request.ListRequestOptions) ([]models.UserLog, string, error)
	Save(ctx context.Context, item models.UserLog) error
}
