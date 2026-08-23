package admin

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	model "github.com/PeaceMelodi/peacerestaurantco/internal/model/admin"
	svc "github.com/PeaceMelodi/peacerestaurantco/internal/service/admin"
)

type FoodProductUploadHandler struct {
	service svc.FoodProductUploadService
}

func NewFoodProductUploadHandler(s svc.FoodProductUploadService) *FoodProductUploadHandler {
	return &FoodProductUploadHandler{service: s}
}

func (h *FoodProductUploadHandler) CreateFood(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input model.CreateFoodProductUploadInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	food, err := h.service.CreateFoodProductUpload(r.Context(), input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(food)
}

func (h *FoodProductUploadHandler) GetAllFoods(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	foods, err := h.service.GetAllFoodProductUploads(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(foods)
}

func (h *FoodProductUploadHandler) DeleteFood(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) > 0 {
			idStr = parts[len(parts)-1]
		}
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid UUID format", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteFoodProductUpload(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "food product deleted successfully"})
}