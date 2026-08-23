package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/jmoiron/sqlx"

	"github.com/PeaceMelodi/peacerestaurantco/internal/config"
	adminhandler "github.com/PeaceMelodi/peacerestaurantco/internal/handler/admin"
	adminrepo "github.com/PeaceMelodi/peacerestaurantco/internal/repository/admin"
	adminservice "github.com/PeaceMelodi/peacerestaurantco/internal/service/admin"
		userhandler "github.com/PeaceMelodi/peacerestaurantco/internal/handler/user"
	userrepo "github.com/PeaceMelodi/peacerestaurantco/internal/repository/user"
	userservice "github.com/PeaceMelodi/peacerestaurantco/internal/service/user"

	_ "github.com/jackc/pgx/v5/stdlib" 
)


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


adminRepository := adminrepo.NewRepository(db)
	adminService := adminservice.NewService(adminRepository, cfg.JWTSecret)
	adminHandler := adminhandler.NewHandler(adminService)
userRepository := userrepo.NewRepository(db)
	userService := userservice.NewService(userRepository, cfg.JWTSecret)
	userHandler := userhandler.NewHandler(userService)

	foodRepository := adminrepo.NewFoodProductUploadRepository(db)
	foodService := adminservice.NewFoodProductUploadService(foodRepository)
	foodHandler := adminhandler.NewFoodProductUploadHandler(foodService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /admin/signup", adminHandler.SignUp)
	mux.HandleFunc("POST /admin/login", adminHandler.Login)
		mux.HandleFunc("POST /admin/forgot-password", adminHandler.ForgotPassword)
	mux.HandleFunc("POST /admin/verify-reset-code", adminHandler.VerifyResetCode)
	mux.HandleFunc("POST /admin/reset-password", adminHandler.ResetPassword)
		mux.HandleFunc("POST /user/signup", userHandler.SignUp)
	mux.HandleFunc("POST /user/login", userHandler.Login)

	authMiddleware := adminhandler.AuthMiddleware(cfg.JWTSecret)
	mux.Handle("GET /admin/me", authMiddleware(http.HandlerFunc(adminHandler.Me)))

		userAuthMiddleware := userhandler.AuthMiddleware(cfg.JWTSecret)
	mux.Handle("GET /user/me", userAuthMiddleware(http.HandlerFunc(userHandler.Me)))
	
mux.Handle("POST /admin/foods", authMiddleware(http.HandlerFunc(foodHandler.CreateFood)))
	mux.Handle("GET /admin/foods", authMiddleware(http.HandlerFunc(foodHandler.GetAllFoods)))
	mux.Handle("DELETE /admin/foods", authMiddleware(http.HandlerFunc(foodHandler.DeleteFood)))


	log.Println("server starting on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}