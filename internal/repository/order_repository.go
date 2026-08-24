package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/PeaceMelodi/peacerestaurantco/internal/model"
	"github.com/jmoiron/sqlx"
)

type OrderRepository interface {
	GetFoodPrice(ctx context.Context, foodID string) (float64, error)
	CreateOrder(ctx context.Context, order *model.Order, items []model.OrderItem) error
	GetOrdersByUserID(ctx context.Context, userID string) ([]model.OrderResponse, error)
	GetAllOrders(ctx context.Context) ([]model.OrderResponse, error)
	UpdateOrderStatus(ctx context.Context, orderID string, status string) error
	GetAnalytics(ctx context.Context) (*model.AnalyticsResponse, error)
}

type orderRepository struct {
	db *sqlx.DB
}

func NewOrderRepository(db *sqlx.DB) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) GetFoodPrice(ctx context.Context, foodID string) (float64, error) {
	var price float64
	query := `SELECT price FROM foods WHERE id = $1`
	err := r.db.GetContext(ctx, &price, query, foodID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("food item not found")
		}
		return 0, err
	}
	return price, nil
}

func (r *orderRepository) CreateOrder(ctx context.Context, order *model.Order, items []model.OrderItem) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	queryOrder := `
		INSERT INTO orders (id, user_id, total_amount, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)`
	_, err = tx.ExecContext(ctx, queryOrder, order.ID, order.UserID, order.TotalAmount, order.Status, order.CreatedAt, order.UpdatedAt)
	if err != nil {
		return err
	}

	queryItem := `
		INSERT INTO order_items (id, order_id, food_id, quantity, price, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`
	for _, item := range items {
		_, err = tx.ExecContext(ctx, queryItem, item.ID, item.OrderID, item.FoodID, item.Quantity, item.Price, item.CreatedAt)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *orderRepository) GetOrdersByUserID(ctx context.Context, userID string) ([]model.OrderResponse, error) {
	query := `
		SELECT o.id, o.user_id, u.name AS customer_name, u.email AS customer_email,
		       o.total_amount, o.status, o.created_at, o.updated_at
		FROM orders o
		JOIN users u ON o.user_id = u.id
		WHERE o.user_id = $1
		ORDER BY o.created_at DESC`

	var orders []model.OrderResponse
	err := r.db.SelectContext(ctx, &orders, query, userID)
	if err != nil {
		return nil, err
	}

	for i := range orders {
		items, err := r.getOrderItems(ctx, orders[i].ID)
		if err != nil {
			return nil, err
		}
		orders[i].Items = items
	}

	return orders, nil
}

func (r *orderRepository) GetAllOrders(ctx context.Context) ([]model.OrderResponse, error) {
	query := `
		SELECT o.id, o.user_id, u.name AS customer_name, u.email AS customer_email,
		       o.total_amount, o.status, o.created_at, o.updated_at
		FROM orders o
		JOIN users u ON o.user_id = u.id
		ORDER BY o.created_at DESC`

	var orders []model.OrderResponse
	err := r.db.SelectContext(ctx, &orders, query)
	if err != nil {
		return nil, err
	}

	for i := range orders {
		items, err := r.getOrderItems(ctx, orders[i].ID)
		if err != nil {
			return nil, err
		}
		orders[i].Items = items
	}

	return orders, nil
}

func (r *orderRepository) UpdateOrderStatus(ctx context.Context, orderID string, status string) error {
	query := `UPDATE orders SET status = $1, updated_at = NOW() WHERE id = $2`
	result, err := r.db.ExecContext(ctx, query, status, orderID)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("order not found")
	}
	return nil
}

func (r *orderRepository) getOrderItems(ctx context.Context, orderID string) ([]model.OrderItemDetail, error) {
	query := `
		SELECT oi.food_id, f.name AS food_name, f.image_url AS image_url, oi.quantity, oi.price
		FROM order_items oi
		JOIN foods f ON oi.food_id = f.id
		WHERE oi.order_id = $1`

	var items []model.OrderItemDetail
	err := r.db.SelectContext(ctx, &items, query, orderID)
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *orderRepository) GetAnalytics(ctx context.Context) (*model.AnalyticsResponse, error) {
	var analytics model.AnalyticsResponse

	// Revenue Queries
	revQuery := `
		SELECT 
			COALESCE(SUM(CASE WHEN created_at >= NOW() - INTERVAL '7 days' THEN total_amount ELSE 0 END), 0) AS weekly,
			COALESCE(SUM(CASE WHEN created_at >= NOW() - INTERVAL '30 days' THEN total_amount ELSE 0 END), 0) AS monthly,
			COALESCE(SUM(CASE WHEN created_at >= NOW() - INTERVAL '365 days' THEN total_amount ELSE 0 END), 0) AS yearly,
			COALESCE(SUM(total_amount), 0) AS lifetime
		FROM orders`
	err := r.db.GetContext(ctx, &analytics.Revenue, revQuery)
	if err != nil {
		return nil, err
	}

	// User Count Queries
	userQuery := `
		SELECT 
			COUNT(CASE WHEN created_at >= NOW() - INTERVAL '7 days' THEN 1 END) AS weekly,
			COUNT(CASE WHEN created_at >= NOW() - INTERVAL '30 days' THEN 1 END) AS monthly,
			COUNT(CASE WHEN created_at >= NOW() - INTERVAL '365 days' THEN 1 END) AS yearly,
			COUNT(*) AS lifetime
		FROM users`
	err = r.db.GetContext(ctx, &analytics.Users, userQuery)
	if err != nil {
		return nil, err
	}

	// Order Count Queries
	orderQuery := `
		SELECT 
			COUNT(CASE WHEN created_at >= NOW() - INTERVAL '7 days' THEN 1 END) AS weekly,
			COUNT(CASE WHEN created_at >= NOW() - INTERVAL '30 days' THEN 1 END) AS monthly,
			COUNT(CASE WHEN created_at >= NOW() - INTERVAL '365 days' THEN 1 END) AS yearly,
			COUNT(*) AS lifetime
		FROM orders`
	err = r.db.GetContext(ctx, &analytics.TotalOrders, orderQuery)
	if err != nil {
		return nil, err
	}

	return &analytics, nil
}