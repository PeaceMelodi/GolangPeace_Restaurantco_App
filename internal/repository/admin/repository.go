package admin

import (
	"context"

	"github.com/google/uuid"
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

func (r *Repository) GetByEmail(ctx context.Context, email string) (*adminmodel.Admin, error) {
	query := `
		SELECT id, name, email, password, created_at, updated_at
		FROM admins
		WHERE email = $1
	`

	var admin adminmodel.Admin
	err := r.db.GetContext(ctx, &admin, query, email)
	if err != nil {
		return nil, err
	}

	return &admin, nil
}

func (r *Repository) CreatePasswordReset(ctx context.Context, reset *adminmodel.PasswordReset) error {
	query := `
		INSERT INTO password_resets (id, admin_id, code, expires_at, used, created_at)
		VALUES (:id, :admin_id, :code, :expires_at, :used, :created_at)
	`

	_, err := r.db.NamedExecContext(ctx, query, reset)
	return err
}

func (r *Repository) GetLatestValidResetByAdminID(ctx context.Context, adminID uuid.UUID) (*adminmodel.PasswordReset, error) {
	query := `
		SELECT id, admin_id, code, expires_at, used, created_at
		FROM password_resets
		WHERE admin_id = $1 AND used = FALSE AND expires_at > now()
		ORDER BY created_at DESC
		LIMIT 1
	`

	var reset adminmodel.PasswordReset
	err := r.db.GetContext(ctx, &reset, query, adminID)
	if err != nil {
		return nil, err
	}

	return &reset, nil
}

func (r *Repository) MarkPasswordResetUsed(ctx context.Context, resetID uuid.UUID) error {
	query := `UPDATE password_resets SET used = TRUE WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, resetID)
	return err
}

func (r *Repository) UpdateAdminPassword(ctx context.Context, adminID uuid.UUID, hashedPassword string) error {
	query := `UPDATE admins SET password = $1, updated_at = now() WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, hashedPassword, adminID)
	return err
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*adminmodel.Admin, error) {
	query := `
		SELECT id, name, email, password, created_at, updated_at
		FROM admins
		WHERE id = $1
	`

	var admin adminmodel.Admin
	err := r.db.GetContext(ctx, &admin, query, id)
	if err != nil {
		return nil, err
	}

	return &admin, nil
}