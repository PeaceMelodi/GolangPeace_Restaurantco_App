package admin
import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	adminmodel "github.com/PeaceMelodi/peacerestaurantco/internal/model/admin"
	adminrepo "github.com/PeaceMelodi/peacerestaurantco/internal/repository/admin"
	"golang.org/x/crypto/bcrypt"
)

var ErrEmailAlreadyExists = errors.New("email already registered")


type Service struct {
	repo *adminrepo.Repository
}

func NewService(repo *adminrepo.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) SignUp(ctx context.Context, req adminmodel.SignUpRequest) (*adminmodel.Admin, error) {
	
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	admin := &adminmodel.Admin{
		ID:        uuid.New(),
		Name:      req.Name,
		Email:     req.Email,
		Password:  string(hashedPassword),
		CreatedAt: now,
		UpdatedAt: now,
	}

	err = s.repo.CreateAdmin(ctx, admin)
	if err != nil {
		// translate Postgres unique violation (email already exists) into a clean, expected error
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrEmailAlreadyExists
		}
		return nil, err
	}

	return admin, nil
}