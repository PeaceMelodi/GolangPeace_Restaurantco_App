package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/jmoiron/sqlx"

	"github.com/PeaceMelodi/peacerestaurantco/internal/config"
	"github.com/PeaceMelodi/peacerestaurantco/internal/handler"
	adminhandler "github.com/PeaceMelodi/peacerestaurantco/internal/handler/admin"
	userhandler "github.com/PeaceMelodi/peacerestaurantco/internal/handler/user"
	"github.com/PeaceMelodi/peacerestaurantco/internal/repository"
	adminrepo "github.com/PeaceMelodi/peacerestaurantco/internal/repository/admin"
	userrepo "github.com/PeaceMelodi/peacerestaurantco/internal/repository/user"
	"github.com/PeaceMelodi/peacerestaurantco/internal/service"
	adminservice "github.com/PeaceMelodi/peacerestaurantco/internal/service/admin"
	userservice "github.com/PeaceMelodi/peacerestaurantco/internal/service/user"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}


func main() {
	cfg := config.Load()

	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET is not set")
	}

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName,
	)

	db, err := sqlx.Connect("pgx", dsn)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	// Auth & Food Services
	adminRepository := adminrepo.NewRepository(db)
	adminService := adminservice.NewService(adminRepository, cfg.JWTSecret)
	adminHandler := adminhandler.NewHandler(adminService)

	userRepository := userrepo.NewRepository(db)
	userService := userservice.NewService(userRepository, cfg.JWTSecret)
	userHandler := userhandler.NewHandler(userService)

	foodRepository := adminrepo.NewFoodProductUploadRepository(db)
	foodService := adminservice.NewFoodProductUploadService(foodRepository)
	foodHandler := adminhandler.NewFoodProductUploadHandler(foodService)

	// Order & Analytics Services
	orderRepository := repository.NewOrderRepository(db)
	orderService := service.NewOrderService(orderRepository)
	orderHandler := handler.NewOrderHandler(orderService)

	// Middlewares
	adminAuthMiddleware := adminhandler.AuthMiddleware(cfg.JWTSecret)
	userAuthMiddleware := userhandler.AuthMiddleware(cfg.JWTSecret)

	mux := http.NewServeMux()

	// Admin Auth Routes
	mux.HandleFunc("POST /admin/signup", adminHandler.SignUp)
	mux.HandleFunc("POST /admin/login", adminHandler.Login)
	mux.HandleFunc("POST /admin/forgot-password", adminHandler.ForgotPassword)
	mux.HandleFunc("POST /admin/verify-reset-code", adminHandler.VerifyResetCode)
	mux.HandleFunc("POST /admin/reset-password", adminHandler.ResetPassword)

	// User Auth Routes
	mux.HandleFunc("POST /user/signup", userHandler.SignUp)
	mux.HandleFunc("POST /user/login", userHandler.Login)

	// Admin Food Routes
	mux.Handle("GET /admin/me", adminAuthMiddleware(http.HandlerFunc(adminHandler.Me)))
	mux.Handle("POST /admin/foods", adminAuthMiddleware(http.HandlerFunc(foodHandler.CreateFood)))
	mux.Handle("GET /admin/foods", adminAuthMiddleware(http.HandlerFunc(foodHandler.GetAllFoods)))
	mux.Handle("DELETE /admin/foods", adminAuthMiddleware(http.HandlerFunc(foodHandler.DeleteFood)))

	// Admin Order & Analytics Routes
	mux.Handle("GET /admin/orders", adminAuthMiddleware(http.HandlerFunc(orderHandler.GetAllOrders)))
	mux.Handle("PATCH /admin/orders", adminAuthMiddleware(http.HandlerFunc(orderHandler.UpdateOrderStatus)))
	mux.Handle("GET /admin/analytics", adminAuthMiddleware(http.HandlerFunc(orderHandler.GetAnalytics)))

	// User Order & Profile Routes
	mux.Handle("GET /user/me", userAuthMiddleware(http.HandlerFunc(userHandler.Me)))
	mux.Handle("POST /user/orders/checkout", userAuthMiddleware(http.HandlerFunc(orderHandler.Checkout)))
	mux.Handle("GET /user/orders", userAuthMiddleware(http.HandlerFunc(orderHandler.GetUserOrders)))

	log.Println("server starting on :8080")
	if err := http.ListenAndServe(":8080", enableCORS(mux)); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}