package services

import (
	"context"
	"user-record-app/internal/api/dto/request"
	"user-record-app/internal/domain/models"
	"user-record-app/internal/repositories"
	"user-record-app/internal/repositories/interfaces"
	"user-record-app/pkg/utils"
)

type UserLogService struct {
	repo interfaces.UserLog
}

func NewUserLogService(repo repositories.Repositories) *UserLogService {
	return &UserLogService{repo: repo.UserLogRepository}
}

func (us *UserLogService) List(
	ctx context.Context,
	req request.ListRequestOptions,
) ([]models.UserLog, string, error) {
	return us.repo.ListByUser(ctx, utils.GetUserToken(ctx), req)
}

func (us *UserLogService) Create(ctx context.Context, log models.UserLog) error {
	return us.repo.Save(ctx, log)
}
