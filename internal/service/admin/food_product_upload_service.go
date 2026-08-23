package admin

import (
	"context"
	"errors"

	"github.com/google/uuid"
	model "github.com/PeaceMelodi/peacerestaurantco/internal/model/admin"
	repo "github.com/PeaceMelodi/peacerestaurantco/internal/repository/admin"
)

type FoodProductUploadService interface {
	CreateFoodProductUpload(ctx context.Context, input model.CreateFoodProductUploadInput) (*model.FoodProductUpload, error)
	GetAllFoodProductUploads(ctx context.Context) ([]model.FoodProductUpload, error)
	DeleteFoodProductUpload(ctx context.Context, id uuid.UUID) error
}

type foodProductUploadService struct {
	repo repo.FoodProductUploadRepository
}

func NewFoodProductUploadService(r repo.FoodProductUploadRepository) FoodProductUploadService {
	return &foodProductUploadService{repo: r}
}

func (s *foodProductUploadService) CreateFoodProductUpload(ctx context.Context, input model.CreateFoodProductUploadInput) (*model.FoodProductUpload, error) {
	if input.Name == "" {
		return nil, errors.New("food name is required")
	}
	if input.Price <= 0 {
		return nil, errors.New("price must be greater than zero")
	}
	if input.ImageURL == "" {
		return nil, errors.New("image URL is required")
	}

	food := &model.FoodProductUpload{
		Name:     input.Name,
		Price:    input.Price,
		ImageURL: input.ImageURL,
	}

	if err := s.repo.Create(ctx, food); err != nil {
		return nil, err
	}

	return food, nil
}

func (s *foodProductUploadService) GetAllFoodProductUploads(ctx context.Context) ([]model.FoodProductUpload, error) {
	return s.repo.GetAll(ctx)
}

func (s *foodProductUploadService) DeleteFoodProductUpload(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return errors.New("invalid food ID")
	}
	return s.repo.Delete(ctx, id)
}