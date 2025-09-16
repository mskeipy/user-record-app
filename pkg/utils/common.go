package utils

import (
	"context"
	"errors"
	"github.com/gofrs/uuid"
	"time"
	"user-record-app/pkg/constants"
	"user-record-app/pkg/logger"
)

func StringToUUID(s string) uuid.UUID {
	return uuid.Must(uuid.FromString(s))
}

func GetId() uuid.UUID {
	id := uuid.Must(uuid.NewV4())
	return id
}

func StringToTime(timeString string) time.Time {
	parseTime, _ := time.Parse("2006-01-02", timeString)
	return parseTime
}

func GetUserToken(ctx context.Context) string {
	value, ok := ctx.Value(constants.TokenUserID).(string)
	if !ok {
		logger.ErrorLog(errors.New("get user token err"), nil)
		return ""
	}
	return value
}
