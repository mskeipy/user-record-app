package main

import (
	"context"
	"fmt"
	"gorm.io/gorm"
	"user-record-app/internal/domain/models"
	"user-record-app/internal/infrastructure/database"
	"user-record-app/pkg/logger"
)

func main() {
	ctx := context.Background()
	db := database.PostgresqlDB(ctx)
	if err := seedUsers(ctx, db); err != nil {
		logger.FatalLog(err, nil)
	}
	logger.InfoLog("Seed completed", nil)
}

func seedUsers(ctx context.Context, db *gorm.DB) error {
	demoUsers := []models.User{
		{Name: "Admin", Email: "admin.demo1@example.com", Password: "P@ssword123"},
		{Name: "user1", Email: "user1.demo2@example.com", Password: "P@ssword123"},
		{Name: "user2", Email: "user2.demo3@example.com", Password: "P@ssword123"},
		{Name: "user3", Email: "user3.demo4@example.com", Password: "P@ssword123"},
		{Name: "user4", Email: "user4.demo5@example.com", Password: "P@ssword123"},
	}

	for _, u := range demoUsers {
		var existing models.User
		err := db.WithContext(ctx).Where("email = ?", u.Email).First(&existing).Error
		if err == nil {
			continue
		}
		if err != nil && err != gorm.ErrRecordNotFound {
			return fmt.Errorf("check existing user failed: %w", err)
		}
		if err := db.WithContext(ctx).Create(&u).Error; err != nil {
			return fmt.Errorf("seed user %s failed: %w", u.Email, err)
		}
	}
	logger.InfoLog("Seeded demo users (if missing)", nil)
	return nil
}


