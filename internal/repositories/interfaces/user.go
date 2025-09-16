package interfaces

import (
	"context"
	"github.com/gofrs/uuid"
	"user-record-app/internal/domain/models"
	"user-record-app/pkg/utils"
)

type User interface {
	Create(ctx context.Context, user *models.User) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	Update(ctx context.Context, id uuid.UUID, fields map[string]interface{}) (*models.User, error)
	List(ctx context.Context, params utils.QueryParams) ([]models.User, int64, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
