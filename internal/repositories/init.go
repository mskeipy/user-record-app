package repositories

import (
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"gorm.io/gorm"
	"user-record-app/internal/repositories/implementations"
	"user-record-app/internal/repositories/interfaces"
)

type Repositories struct {
	UserRepository    interfaces.User
	UserLogRepository interfaces.UserLog
}

func NewRepositories(db *gorm.DB, dynamo *dynamodb.DynamoDB) *Repositories {
	return &Repositories{
		UserRepository:    implementations.NewUserRepository(db),
		UserLogRepository: implementations.NewUserLogRepository(dynamo),
	}
}
