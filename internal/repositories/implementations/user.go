package implementations

import (
	"context"
	"github.com/gofrs/uuid"
	"gorm.io/gorm"
	"user-record-app/internal/domain/models"
	"user-record-app/internal/infrastructure/database"
	"user-record-app/internal/repositories/interfaces"
	"user-record-app/pkg/utils"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) interfaces.User {
	return &UserRepository{db: db}
}

func (repo *UserRepository) StandardQuery(ctx context.Context) *gorm.DB {
	return database.PostgresqlDB(ctx)
}
func (*UserRepository) Create(ctx context.Context, user *models.User) error {
	return database.Transaction(ctx, func(tx *gorm.DB) error {
		return database.PostgresqlDB(ctx).Create(user).Error
	})
}

func (repo *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	if err := repo.StandardQuery(ctx).
		Where("email = ?", email).
		First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (repo *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	user := models.User{ID: id}
	if err := repo.StandardQuery(ctx).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (repo *UserRepository) Update(
	ctx context.Context,
	id uuid.UUID,
	fields map[string]interface{},
) (*models.User, error) {
	var user models.User
	err := database.Transaction(ctx,
		func(tx *gorm.DB) error {
			err := database.PostgresqlDB(ctx).Model(&models.User{ID: id}).Updates(fields).Error
			if err != nil {
				return err
			}
			return tx.First(&user, "id = ?", id).Error
		},
	)
	return &user, err
}

func (repo *UserRepository) List(
	ctx context.Context,
	params utils.QueryParams,
) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	query := repo.StandardQuery(ctx)

	query = utils.ApplyFilters(query, params.Filters)

	err := query.Order(params.SortBy + " " + params.Order).
		Limit(params.PageSize).
		Offset((params.Page - 1) * params.PageSize).
		Find(&users).
		Offset(-1).Limit(-1).Count(&total).
		Error

	return users, total, err
}

func (repo *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return database.Transaction(ctx, func(tx *gorm.DB) (err error) {
		user := models.User{ID: id}
		return tx.Delete(&user).Error
	})
}
