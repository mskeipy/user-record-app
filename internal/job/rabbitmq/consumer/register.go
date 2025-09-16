package consumer

import (
	"user-record-app/internal/services"
	"user-record-app/pkg/constants"
	"user-record-app/pkg/job/rabbitmq"
)

func Register(r *rabbitmq.RabbitMQ, app *services.AppServices) {
	// Reset password
	r.Consume(constants.ResetPasswordQueue, HandleResetPasswordMessage)

	// User logs
	userLogHandler := NewUserLogHandler(app.UserLogService)
	r.Consume(constants.UserLogsQueue, userLogHandler.Handle)
}
