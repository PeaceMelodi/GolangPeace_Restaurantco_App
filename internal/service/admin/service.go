package admin

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	adminmodel "github.com/PeaceMelodi/peacerestaurantco/internal/model/admin"
	adminrepo "github.com/PeaceMelodi/peacerestaurantco/internal/repository/admin"
	"golang.org/x/crypto/bcrypt"
)


var ErrEmailAlreadyExists = errors.New("email already registered")

var ErrInvalidCredentials = errors.New("invalid email or password")

var ErrInvalidOrExpiredCode = errors.New("invalid or expired reset code")

// ErrInvalidResetToken is returned when the reset token (from code verification) is invalid.
var ErrInvalidResetToken = errors.New("invalid or expired reset token")

// Service handles admin business logic.
type Service struct {
	repo      *adminrepo.Repository
	jwtSecret string
}

// NewService creates a new admin Service.
func NewService(repo *adminrepo.Repository, jwtSecret string) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret}
}

// SignUp creates a new admin account: hashes the password, sets metadata, and saves it.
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
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrEmailAlreadyExists
		}
		return nil, err
	}

	return admin, nil
}

func (s *Service) Login(ctx context.Context, req adminmodel.LoginRequest) (string, error) {
	admin, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(req.Password)); err != nil {
		return "", ErrInvalidCredentials
	}

	claims := jwt.MapClaims{
		"admin_id": admin.ID.String(),
		"email":    admin.Email,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}


func (s *Service) ForgotPassword(ctx context.Context, req adminmodel.ForgotPasswordRequest) error {
	admin, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		
		return nil
	}

	code := generateResetCode()

	reset := &adminmodel.PasswordReset{
		ID:        uuid.New(),
		AdminID:   admin.ID,
		Code:      code,
		ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
		Used:      false,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.repo.CreatePasswordReset(ctx, reset); err != nil {
		return err
	}

	
	log.Printf("[PASSWORD RESET] code for %s: %s (expires in 15 minutes)", admin.Email, code)

	return nil
}


func (s *Service) VerifyResetCode(ctx context.Context, req adminmodel.VerifyResetCodeRequest) (string, error) {
	admin, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		return "", ErrInvalidOrExpiredCode
	}

	reset, err := s.repo.GetLatestValidResetByAdminID(ctx, admin.ID)
	if err != nil {
		return "", ErrInvalidOrExpiredCode
	}

	if reset.Code != req.Code {
		return "", ErrInvalidOrExpiredCode
	}

	if err := s.repo.MarkPasswordResetUsed(ctx, reset.ID); err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"admin_id": admin.ID.String(),
		"purpose":  "password_reset",
		"exp":      time.Now().Add(10 * time.Minute).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}


func (s *Service) ResetPassword(ctx context.Context, req adminmodel.ResetPasswordRequest) error {
	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(req.ResetToken, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.jwtSecret), nil
	})
	if err != nil || !token.Valid {
		return ErrInvalidResetToken
	}

	purpose, _ := claims["purpose"].(string)
	if purpose != "password_reset" {
		return ErrInvalidResetToken
	}

	adminIDStr, _ := claims["admin_id"].(string)
	adminID, err := uuid.Parse(adminIDStr)
	if err != nil {
		return ErrInvalidResetToken
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.repo.UpdateAdminPassword(ctx, adminID, string(hashedPassword))
}


func generateResetCode() string {
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*adminmodel.Admin, error) {
	return s.repo.GetByID(ctx, id)
}