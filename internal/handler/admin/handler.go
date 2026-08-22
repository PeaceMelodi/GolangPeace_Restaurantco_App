package admin

import (
	"encoding/json"
	"errors"
	"net/http"

	adminmodel "github.com/PeaceMelodi/peacerestaurantco/internal/model/admin"
	adminservice "github.com/PeaceMelodi/peacerestaurantco/internal/service/admin"
)


type Handler struct {
	service *adminservice.Service
}

func NewHandler(service *adminservice.Service) *Handler {
	return &Handler{service: service}
}


func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	var req adminmodel.SignUpRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	
	if req.Name == "" || req.Email == "" || req.Password == "" {
		http.Error(w, "name, email, and password are required", http.StatusBadRequest)
		return
	}
	if len(req.Password) < 8 {
		http.Error(w, "password must be at least 8 characters", http.StatusBadRequest)
		return
	}

	admin, err := h.service.SignUp(r.Context(), req)
	if err != nil {
		if errors.Is(err, adminservice.ErrEmailAlreadyExists) {
			http.Error(w, "email already registered", http.StatusConflict)
			return
		}
		http.Error(w, "failed to create admin", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(admin)
}