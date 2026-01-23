package transport

import (
	"context"
	"encoding/json"
	"forleha/internal/auth/dto"
	"net/http"
)

type Handler struct {
	authService AuthService
}
type AuthService interface {
	Register(ctx context.Context, email string, password string, fullName string) error
	Login(ctx context.Context, email string, password string) (string, error)
}
func NewHandler(authService AuthService) *Handler {
	return &Handler{authService: authService}
}
func (h *Handler) Register (w http.ResponseWriter, r *http.Request)  {
	var req dto.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		 http.Error(w, "Неверный формат запроса", http.StatusBadRequest)
		return
	}
	err := h.authService.Register(r.Context(), req.Email, req.Password, req.FullName)
	if err != nil {
		 http.Error(w, "Неверный формат запроса", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
}
func (h *Handler) Login ( w http.ResponseWriter, r *http.Request){
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный формат запроса", http.StatusBadRequest)
		return
	}

	token, err := h.authService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		http.Error(w, "Неверный формат запроса", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token})
	w.WriteHeader(http.StatusOK)
}