package services

import (
	"user-record-app/internal/repositories"
	"user-record-app/pkg/job/rabbitmq"
)

type AppServices struct {
	AuthService    *AuthServices
	UserService    *UserService
	UserLogService *UserLogService
}

func NewAppServices(repo *repositories.Repositories, rabbit *rabbitmq.RabbitMQ) *AppServices {
	return &AppServices{
		AuthService:    NewAuthServices(*repo, rabbit),
		UserService:    NewUserService(*repo, rabbit),
		UserLogService: NewUserLogService(*repo),
	}
}
