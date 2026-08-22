package admin

import (
	"context"

	"github.com/jmoiron/sqlx"
	adminmodel "github.com/PeaceMelodi/peacerestaurantco/internal/model/admin" 
)


type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateAdmin(ctx context.Context, admin *adminmodel.Admin) error {
	query := `
		INSERT INTO admins (id, name, email, password, created_at, updated_at)
		VALUES (:id, :name, :email, :password, :created_at, :updated_at)
	`

	_, err := r.db.NamedExecContext(ctx, query, admin)
	if err != nil {
		return err
	}

	return nil
}