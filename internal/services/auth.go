package services

import (
	"context"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"html/template"
	"log"
	"strings"
	"time"
	"user-record-app/internal/api/dto/request"
	"user-record-app/internal/repositories"
	"user-record-app/internal/repositories/interfaces"
	"user-record-app/pkg/config"
	"user-record-app/pkg/constants"
	"user-record-app/pkg/job/rabbitmq"
	"user-record-app/pkg/job/rabbitmq/consumer"
	"user-record-app/pkg/logger"
	"user-record-app/pkg/utils"
)

type AuthServices struct {
	UserRepo interfaces.User
	rabbit   *rabbitmq.RabbitMQ
}

func NewAuthServices(repo repositories.Repositories, rabbit *rabbitmq.RabbitMQ) *AuthServices {
	return &AuthServices{
		UserRepo: repo.UserRepository,
		rabbit:   rabbit,
	}
}

func (s *AuthServices) Authenticate(ctx context.Context, req request.LoginRequest) (token string, err error) {
	user, err := s.UserRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	match := utils.ComparePassword(user.Password, req.Password)
	if !match {
		return "", errors.New("invalid email or password")
	}

	payload := consumer.UserLogsPayload{
		UserID:     user.ID.String(),
		Event:      constants.UserLoginEvent,
		Data:       fmt.Sprintf("name: %s, email: %s", user.Name, user.Email),
		Timestamps: time.Now().Format(constants.ISO8601),
	}
	err = s.rabbit.Publish(constants.UserLogsQueue, payload)
	if err != nil {
		logger.ErrorLog(err, nil)
	}

	return utils.GenerateToken(user.ID.String(), user.Email)
}

func (s *AuthServices) GenerateAndSendResetToken(ctx *gin.Context, email string) error {
	user, err := s.UserRepo.FindByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	resetToken, err := utils.GenerateResetPasswordToken(email)
	if err != nil {
		return fmt.Errorf("failed to generate reset token")
	}
	resetLink := strings.NewReplacer(
		":url", config.Global.AppApiUrl,
		":token", resetToken,
	).Replace(constants.ResetPasswordUrl)
	payload := consumer.ResetPasswordPayload{
		Email:     email,
		Name:      user.Name,
		ResetLink: template.URL(resetLink),
	}
	log.Println(payload)
	return s.rabbit.Publish(constants.ResetPasswordQueue, payload)
}

func (s *AuthServices) ResetPassword(ctx context.Context, req request.ResetPasswordRequest) error {
	tokenClaims, err := utils.VerifyResetPasswordToken(req.Token)
	if err != nil {
		log.Printf("failed to verify token: %v", err)
		return err
	}

	email := tokenClaims.Email
	user, err := s.UserRepo.FindByEmail(ctx, email)
	if err != nil {
		return err
	}
	password, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	_, err = s.UserRepo.Update(ctx, user.ID, map[string]interface{}{"password": password})
	if err != nil {
		return err
	}

	payload := consumer.UserLogsPayload{
		UserID:     user.ID.String(),
		Event:      constants.UserResetPasswordEvent,
		Data:       fmt.Sprintf("name: %s, email: %s", user.Name, user.Email),
		Timestamps: time.Now().Format(constants.ISO8601),
	}
	err = s.rabbit.Publish(constants.UserLogsQueue, payload)
	if err != nil {
		logger.ErrorLog(err, nil)
	}
	return nil
}
