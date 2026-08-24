package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/PeaceMelodi/peacerestaurantco/internal/model"
	"github.com/PeaceMelodi/peacerestaurantco/internal/repository"
	"github.com/google/uuid"
)

type OrderService interface {
	Checkout(ctx context.Context, userID string, req model.CheckoutRequest) (*model.OrderResponse, error)
	GetUserOrders(ctx context.Context, userID string) ([]model.OrderResponse, error)
	GetAllOrders(ctx context.Context) ([]model.OrderResponse, error)
	UpdateOrderStatus(ctx context.Context, orderID string, status string) error
	GetAnalytics(ctx context.Context) (*model.AnalyticsResponse, error)
}

type orderService struct {
	orderRepo repository.OrderRepository
}

func NewOrderService(orderRepo repository.OrderRepository) OrderService {
	return &orderService{orderRepo: orderRepo}
}

func (s *orderService) Checkout(ctx context.Context, userID string, req model.CheckoutRequest) (*model.OrderResponse, error) {
	if len(req.Items) == 0 {
		return nil, errors.New("cart cannot be empty")
	}

	// Validate mock card details
	cardNum := strings.ReplaceAll(req.Card.CardNumber, " ", "")
	if len(cardNum) < 12 || len(cardNum) > 19 {
		return nil, errors.New("invalid card number: must be between 12 and 19 digits")
	}
	if strings.TrimSpace(req.Card.Expiry) == "" {
		return nil, errors.New("card expiry date is required")
	}
	if len(strings.TrimSpace(req.Card.CVV)) < 3 {
		return nil, errors.New("invalid CVV: must be at least 3 digits")
	}

	orderID := uuid.New().String()
	now := time.Now().UTC()

	var orderItems []model.OrderItem
	var totalAmount float64

	for _, item := range req.Items {
		if item.Quantity <= 0 {
			return nil, fmt.Errorf("invalid quantity for food item %s", item.FoodID)
		}

		price, err := s.orderRepo.GetFoodPrice(ctx, item.FoodID)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch food price for item %s: %w", item.FoodID, err)
		}

		itemTotal := price * float64(item.Quantity)
		totalAmount += itemTotal

		orderItems = append(orderItems, model.OrderItem{
			ID:        uuid.New().String(),
			OrderID:   orderID,
			FoodID:    item.FoodID,
			Quantity:  item.Quantity,
			Price:     price,
			CreatedAt: now,
		})
	}

	order := &model.Order{
		ID:          orderID,
		UserID:      userID,
		TotalAmount: totalAmount,
		Status:      model.StatusFoodOnItsWay,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.orderRepo.CreateOrder(ctx, order, orderItems); err != nil {
		return nil, fmt.Errorf("failed to process order: %w", err)
	}

	
	userOrders, err := s.orderRepo.GetOrdersByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("order created but failed to fetch summary: %w", err)
	}

	for _, o := range userOrders {
		if o.ID == orderID {
			return &o, nil
		}
	}

	return nil, errors.New("order created but response mapping failed")
}

func (s *orderService) GetUserOrders(ctx context.Context, userID string) ([]model.OrderResponse, error) {
	return s.orderRepo.GetOrdersByUserID(ctx, userID)
}

func (s *orderService) GetAllOrders(ctx context.Context) ([]model.OrderResponse, error) {
	return s.orderRepo.GetAllOrders(ctx)
}

func (s *orderService) UpdateOrderStatus(ctx context.Context, orderID string, status string) error {
	validStatuses := map[string]bool{
		model.StatusFoodOnItsWay:    true,
		model.StatusFoodAlmostThere: true,
		model.StatusFoodHasArrived:  true,
	}

	if !validStatuses[status] {
		return fmt.Errorf("invalid status: must be one of FOOD_ON_ITS_WAY, FOOD_ALMOST_THERE, FOOD_HAS_ARRIVED")
	}

	return s.orderRepo.UpdateOrderStatus(ctx, orderID, status)
}

func (s *orderService) GetAnalytics(ctx context.Context) (*model.AnalyticsResponse, error) {
	return s.orderRepo.GetAnalytics(ctx)
}