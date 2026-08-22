package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jmoiron/sqlx"

	adminhandler "github.com/PeaceMelodi/peacerestaurantco/internal/handler/admin"
	adminrepo "github.com/PeaceMelodi/peacerestaurantco/internal/repository/admin"
	adminservice "github.com/PeaceMelodi/peacerestaurantco/internal/service/admin"

	_ "github.com/jackc/pgx/v5/stdlib" 
)


func main() {

dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "postgres"),
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_NAME", "restaurantco"),
	)


db, err := sqlx.Connect("pgx", dsn)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

adminRepository := adminrepo.NewRepository(db)
	adminService := adminservice.NewService(adminRepository)
	adminHandler := adminhandler.NewHandler(adminService)

mux := http.NewServeMux()
	mux.HandleFunc("POST /admin/signup", adminHandler.SignUp)

	log.Println("server starting on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}