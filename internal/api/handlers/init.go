package handlers

import (
	"user-record-app/internal/services"
)

type AppHandlers struct {
	AuthHandler    *AuthHandler
	UserHandler    *UserHandler
	UserLogHandler *UserLogHandler
}

func NewAppHandlers(services *services.AppServices) *AppHandlers {
	return &AppHandlers{
		AuthHandler:    NewAuthHandler(*services.AuthService, *services.UserService),
		UserHandler:    NewUserHandler(*services.UserService),
		UserLogHandler: NewUserLog(*services.UserLogService),
	}
}
