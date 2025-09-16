package implementations

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"user-record-app/internal/api/dto/request"
	"user-record-app/internal/domain/models"
	"user-record-app/internal/repositories/interfaces"
)

const userLogsTable = "UserLogs"

type UserLogRepository struct {
	dynamo *dynamodb.DynamoDB
}

func NewUserLogRepository(dynamo *dynamodb.DynamoDB) interfaces.UserLog {
	return &UserLogRepository{dynamo}
}

func (r *UserLogRepository) ListByUser(
	ctx context.Context,
	userID string,
	opts request.ListRequestOptions,
) ([]models.UserLog, string, error) {
	if opts.Limit <= 0 {
		opts.Limit = 20
	}

	keyCond := "UserID = :uid"
	exprValues := map[string]*dynamodb.AttributeValue{":uid": {S: aws.String(userID)}}
	if opts.From != "" && opts.To != "" {
		keyCond += " AND Timestamps BETWEEN :from AND :to"
		exprValues[":from"] = &dynamodb.AttributeValue{S: aws.String(opts.From)}
		exprValues[":to"] = &dynamodb.AttributeValue{S: aws.String(opts.To)}
	} else if opts.From != "" {
		keyCond += " AND Timestamps >= :from"
		exprValues[":from"] = &dynamodb.AttributeValue{S: aws.String(opts.From)}
	} else if opts.To != "" {
		keyCond += " AND Timestamps <= :to"
		exprValues[":to"] = &dynamodb.AttributeValue{S: aws.String(opts.To)}
	}

	var filterExpr *string
	if opts.Event != "" {
		fe := "Event = :event"
		filterExpr = aws.String(fe)
		exprValues[":event"] = &dynamodb.AttributeValue{S: aws.String(opts.Event)}
	}

	var startKey map[string]*dynamodb.AttributeValue
	if opts.PageToken != "" {
		decoded, err := base64.StdEncoding.DecodeString(opts.PageToken)
		if err == nil {
			_ = json.Unmarshal(decoded, &startKey)
		}
	}

	out, err := r.dynamo.QueryWithContext(ctx, &dynamodb.QueryInput{
		TableName:                 aws.String(userLogsTable),
		KeyConditionExpression:    aws.String(keyCond),
		ExpressionAttributeValues: exprValues,
		ExclusiveStartKey:         startKey,
		Limit:                     aws.Int64(opts.Limit),
		ScanIndexForward:          aws.Bool(opts.Asc),
		FilterExpression:          filterExpr,
	})
	if err != nil {
		return nil, "", err
	}

	// Map items
	result := make([]models.UserLog, 0, len(out.Items))
	for _, it := range out.Items {
		result = append(result, models.UserLog{
			UserID:     aws.StringValue(it["UserID"].S),
			Timestamps: aws.StringValue(it["Timestamps"].S),
			Event:      aws.StringValue(it["Event"].S),
			Data:       aws.StringValue(it["Data"].S),
		})
	}

	var nextToken string
	if len(out.LastEvaluatedKey) > 0 {
		raw, _ := json.Marshal(out.LastEvaluatedKey)
		nextToken = base64.StdEncoding.EncodeToString(raw)
	}

	return result, nextToken, nil
}

func (r *UserLogRepository) Save(ctx context.Context, item models.UserLog) error {
	_, err := r.dynamo.PutItemWithContext(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(userLogsTable),
		Item: map[string]*dynamodb.AttributeValue{
			"UserID":     {S: aws.String(item.UserID)},
			"Timestamps": {S: aws.String(item.Timestamps)},
			"Event":      {S: aws.String(item.Event)},
			"Data":       {S: aws.String(item.Data)},
		},
		ConditionExpression: aws.String("attribute_not_exists(UserID) AND attribute_not_exists(Timestamps)"),
	})
	return err
}
