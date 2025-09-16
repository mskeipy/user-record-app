package main

import (
	"context"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/awserr"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"user-record-app/internal/infrastructure/database"
	"user-record-app/pkg/logger"
)

const (
	DynamoUserLogTableName = "UserLogs"
	DynamoUserLogPartition = "UserID"
	DynamoUserLogSort      = "Timestamps"
)

func migrateDynamo(ctx context.Context) {
	client := database.DynamoDB(ctx)

	logger.InfoLog("Start DynamoDB initialization", nil)

	if err := ensureDynamoTable(ctx, client, DynamoUserLogTableName, DynamoUserLogPartition, DynamoUserLogSort); err != nil {
		logger.FatalLog(err, nil)
		return
	}

	logger.InfoLog("DynamoDB initialized successfully", nil)
}

func ensureDynamoTable(
	ctx context.Context, 
	client *dynamodb.DynamoDB, tableName, partitionKey, sortKey string) error {
	_, err := client.DescribeTableWithContext(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(tableName)})
	if err == nil {
		return nil
	}

	if awsErr, ok := err.(awserr.Error); !ok || awsErr.Code() != dynamodb.ErrCodeResourceNotFoundException {
		return err
	}

	logger.InfoLog("Creating DynamoDB table: "+tableName, nil)
	_, err = client.CreateTableWithContext(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String(tableName),
		AttributeDefinitions: []*dynamodb.AttributeDefinition{
			{AttributeName: aws.String(partitionKey), AttributeType: aws.String(dynamodb.ScalarAttributeTypeS)},
			{AttributeName: aws.String(sortKey), AttributeType: aws.String(dynamodb.ScalarAttributeTypeS)},
		},
		KeySchema: []*dynamodb.KeySchemaElement{
			{AttributeName: aws.String(partitionKey), KeyType: aws.String(dynamodb.KeyTypeHash)},
			{AttributeName: aws.String(sortKey), KeyType: aws.String(dynamodb.KeyTypeRange)},
		},
		BillingMode: aws.String(dynamodb.BillingModePayPerRequest),
	})
	if err != nil {
		return err
	}

	if waitErr := client.WaitUntilTableExistsWithContext(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(tableName)}); waitErr != nil {
		return waitErr
	}
	return nil
}


