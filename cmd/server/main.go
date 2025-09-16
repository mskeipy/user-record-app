package main

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	router "user-record-app/internal/api"
	"user-record-app/internal/api/handlers"
	"user-record-app/internal/api/middleware"
	"user-record-app/internal/infrastructure/database"
	internalConsumer "user-record-app/internal/job/rabbitmq/consumer"
	"user-record-app/internal/repositories"
	"user-record-app/internal/services"
	"user-record-app/pkg/config"
	"user-record-app/pkg/job/rabbitmq"
	"user-record-app/pkg/logger"
	"user-record-app/pkg/validators"
)

func init() {
	config.InitApp()
}

func main() {
	logger.InitLogger(config.Global.AppName)

	db := database.PostgresqlDB(context.Background())
	dynamo := database.DynamoDB(context.Background())
	server := setupServer()

	rabbit := rabbitmq.InitRabbitMQ()

	// Init Repositories, Services, Handlers
	initRepository := repositories.NewRepositories(db, dynamo)
	initService := services.NewAppServices(initRepository, rabbit)
	initHandler := handlers.NewAppHandlers(initService)

	internalConsumer.Register(rabbit, initService)
	router.SetupRoutes(server, initHandler)

	restPort := fmt.Sprintf(":%s", config.Global.RestPort)
	logger.Logger.Info().Msg("Starting server on port " + restPort)
	if err := server.Run(restPort); err != nil {
		logger.Logger.Fatal().Err(err).Msg("Failed to start server")
	}
}

func setupServer() *gin.Engine {
	r := gin.Default()
	validators.SetupValidator()
	r.Use(middleware.CORS())
	r.Use(middleware.LoggingMiddleware())
	// Serve static UI
	r.Static("/app", "./web")
	return r
}
