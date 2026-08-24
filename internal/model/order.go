package model

import "time"

const (
	StatusFoodOnItsWay    = "FOOD_ON_ITS_WAY"
	StatusFoodAlmostThere = "FOOD_ALMOST_THERE"
	StatusFoodHasArrived  = "FOOD_HAS_ARRIVED"
)

type Order struct {
	ID          string    `db:"id" json:"id"`
	UserID      string    `db:"user_id" json:"user_id"`
	TotalAmount float64   `db:"total_amount" json:"total_amount"`
	Status      string    `db:"status" json:"status"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

type OrderItem struct {
	ID        string    `db:"id" json:"id"`
	OrderID   string    `db:"order_id" json:"order_id"`
	FoodID    string    `db:"food_id" json:"food_id"`
	Quantity  int       `db:"quantity" json:"quantity"`
	Price     float64   `db:"price" json:"price"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type CartItem struct {
	FoodID   string `json:"food_id"`
	Quantity int    `json:"quantity"`
}

type PaymentCard struct {
	CardNumber string `json:"card_number"`
	Expiry     string `json:"expiry"`
	CVV        string `json:"cvv"`
}

type CheckoutRequest struct {
	Items []CartItem  `json:"items"`
	Card  PaymentCard `json:"card"`
}

type OrderItemDetail struct {
	FoodID   string  `json:"food_id" db:"food_id"`
	FoodName string  `json:"food_name" db:"food_name"`
	ImageURL string  `json:"image_url" db:"image_url"`
	Quantity int     `json:"quantity" db:"quantity"`
	Price    float64 `json:"price" db:"price"`
}

type OrderResponse struct {
	ID            string            `json:"id" db:"id"`
	UserID        string            `json:"user_id" db:"user_id"`
	CustomerName  string            `json:"customer_name" db:"customer_name"`
	CustomerEmail string            `json:"customer_email" db:"customer_email"`
	TotalAmount   float64           `json:"total_amount" db:"total_amount"`
	Status        string            `json:"status" db:"status"`
	Items         []OrderItemDetail `json:"items"`
	CreatedAt     time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at" db:"updated_at"`
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status"`
}

type TimeMetrics struct {
	Weekly   float64 `json:"weekly"`
	Monthly  float64 `json:"monthly"`
	Yearly   float64 `json:"yearly"`
	Lifetime float64 `json:"lifetime"`
}

type CountMetrics struct {
	Weekly   int64 `json:"weekly"`
	Monthly  int64 `json:"monthly"`
	Yearly   int64 `json:"yearly"`
	Lifetime int64 `json:"lifetime"`
}

type AnalyticsResponse struct {
	Revenue     TimeMetrics  `json:"revenue"`
	Users       CountMetrics `json:"users"`
	TotalOrders CountMetrics `json:"total_orders"`
}