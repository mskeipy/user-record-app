package services

import (
	"context"
	"errors"
	"fmt"
	"github.com/gofrs/uuid"
	"time"
	"user-record-app/internal/api/dto/request"
	"user-record-app/internal/domain/models"
	"user-record-app/internal/repositories"
	"user-record-app/internal/repositories/interfaces"
	"user-record-app/pkg/constants"
	"user-record-app/pkg/job/rabbitmq"
	"user-record-app/pkg/job/rabbitmq/consumer"
	"user-record-app/pkg/logger"
	"user-record-app/pkg/utils"
)

type UserService struct {
	UserRepo interfaces.User
	rabbit   *rabbitmq.RabbitMQ
}

func NewUserService(
	repo repositories.Repositories,
	rabbit *rabbitmq.RabbitMQ,
) *UserService {
	return &UserService{repo.UserRepository, rabbit}
}

func (s *UserService) Register(ctx context.Context, req request.RegisterRequest) (*models.User, error) {
	existingUser, _ := s.UserRepo.FindByEmail(ctx, req.Email)
	if existingUser != nil {
		return nil, errors.New("email already registered")
	}

	user := &models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}
	err := s.UserRepo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	userLogId := utils.GetUserToken(ctx)
	if userLogId == "" {
		userLogId = user.ID.String()
	}

	payload := consumer.UserLogsPayload{
		UserID:     userLogId,
		Event:      constants.UserCreateEvent,
		Data:       fmt.Sprintf("name: %s, email: %s", user.Name, user.Email),
		Timestamps: time.Now().Format(constants.ISO8601),
	}
	err = s.rabbit.Publish(constants.UserLogsQueue, payload)
	if err != nil {
		logger.ErrorLog(err, nil)
	}

	return user, nil
}

func (s *UserService) Get(ctx context.Context, id uuid.UUID) (*models.User, error) {
	user, err := s.UserRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	payload := consumer.UserLogsPayload{
		UserID:     utils.GetUserToken(ctx),
		Event:      constants.UserGetEvent,
		Data:       fmt.Sprintf("name: %s, email: %s", user.Name, user.Email),
		Timestamps: time.Now().Format(constants.ISO8601),
	}
	err = s.rabbit.Publish(constants.UserLogsQueue, payload)
	if err != nil {
		logger.ErrorLog(err, nil)
	}

	return user, nil
}

func (s *UserService) Update(ctx context.Context, id uuid.UUID, req request.UpdateUserRequest) (*models.User, error) {
	user, err := s.UserRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	user, err = s.UserRepo.Update(ctx, id, req.ToMap())
	if err != nil {
		return nil, err
	}

	payload := consumer.UserLogsPayload{
		UserID:     utils.GetUserToken(ctx),
		Event:      constants.UserUpdateEvent,
		Data:       fmt.Sprintf("name: %s, email: %s", user.Name, user.Email),
		Timestamps: time.Now().Format(constants.ISO8601),
	}
	err = s.rabbit.Publish(constants.UserLogsQueue, payload)
	if err != nil {
		logger.ErrorLog(err, nil)
	}

	return user, nil
}

func (s *UserService) List(
	ctx context.Context,
	req request.ListRequest,
) ([]models.User, int64, error) {
	queryParam := utils.ParseQueryParams(
		req.Page,
		req.Size,
		req.Sort,
		req.Order,
		req.Filter,
	)
	return s.UserRepo.List(ctx, queryParam)
}

func (s *UserService) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	user, err := s.UserRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	err = s.UserRepo.Delete(ctx, id)
	if err != nil {
		return err
	}

	payload := consumer.UserLogsPayload{
		UserID:     utils.GetUserToken(ctx),
		Event:      constants.UserDeleteEvent,
		Data:       fmt.Sprintf("name: %s, email: %s", user.Name, user.Email),
		Timestamps: time.Now().Format(constants.ISO8601),
	}
	err = s.rabbit.Publish(constants.UserLogsQueue, payload)
	if err != nil {
		logger.ErrorLog(err, nil)
	}

	return err
}
