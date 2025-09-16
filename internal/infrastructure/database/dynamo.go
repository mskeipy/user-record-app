package database

import (
	"context"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	awsSession "user-record-app/pkg/aws"
)

func DynamoDB(ctx context.Context) *dynamodb.DynamoDB {
	db := InitDynamo(ctx)
	return db
}

func InitDynamo(ctx context.Context) *dynamodb.DynamoDB {
	sess := awsSession.NewDynamoSession()
	db := dynamodb.New(sess)
	return db
}
