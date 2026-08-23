package admin

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	model "github.com/PeaceMelodi/peacerestaurantco/internal/model/admin"
)

type FoodProductUploadRepository interface {
	Create(ctx context.Context, food *model.FoodProductUpload) error
	GetAll(ctx context.Context) ([]model.FoodProductUpload, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type foodProductUploadRepository struct {
	db *sqlx.DB
}

func NewFoodProductUploadRepository(db *sqlx.DB) FoodProductUploadRepository {
	return &foodProductUploadRepository{db: db}
}

func (r *foodProductUploadRepository) Create(ctx context.Context, food *model.FoodProductUpload) error {
	query := `
		INSERT INTO foods (name, price, image_url)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRowContext(ctx, query, food.Name, food.Price, food.ImageURL).
		Scan(&food.ID, &food.CreatedAt, &food.UpdatedAt)
	return err
}

func (r *foodProductUploadRepository) GetAll(ctx context.Context) ([]model.FoodProductUpload, error) {
	var foods []model.FoodProductUpload
	query := `SELECT id, name, price, image_url, created_at, updated_at FROM foods ORDER BY created_at DESC`
	
	// sqlx SelectContext automatically maps the rows to the struct using the db:"..." tags
	err := r.db.SelectContext(ctx, &foods, query)
	return foods, err
}

func (r *foodProductUploadRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM foods WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}