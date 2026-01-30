package transport

import (
	"context"
	"encoding/json"
	"notification/internal/notification/dto"
	"notification/internal/notification/models"
	"net/http"
	"strconv"

	"github.com/google/uuid"
)

type Handler struct {
	notificationService NotificationService
}

type NotificationService interface {
	SendGenericNotification(ctx context.Context, userID uuid.UUID, typee string, subject string, body string) error
	GetNotificationHistory(ctx context.Context, userID uuid.UUID, limit int32, offset int32) (notifications []models.Notification, totalCount int32, err error)
	GetNotificationStatus(ctx context.Context, notificationID uuid.UUID) (*models.Notification, error)
	ValidateToken(ctx context.Context, token string) (uuid.UUID, error)
	Health(ctx context.Context) error
}

func NewHandler(notificationService NotificationService) *Handler {
	return &Handler{notificationService: notificationService}
}

// SendNotification - POST /api/v1/notifications/send
func (h *Handler) SendNotification(w http.ResponseWriter, r *http.Request) {
	var req dto.NotificationParams

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.notificationService.SendGenericNotification(r.Context(), req.UserID, req.Type, req.Subject, req.Body); err != nil {
		http.Error(w, "Failed to send notification: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// GetNotificationHistory - GET /api/v1/notifications/history?user_id=UUID&limit=10&offset=0
func (h *Handler) GetNotificationHistory(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		http.Error(w, "Missing user_id parameter", http.StatusBadRequest)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user_id format", http.StatusBadRequest)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 10
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	offset := 0
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			offset = o
		}
	}

	notifications, totalCount, err := h.notificationService.GetNotificationHistory(r.Context(), userID, int32(limit), int32(offset))
	if err != nil {
		http.Error(w, "Failed to get history: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"notifications": notifications,
		"total_count":   totalCount,
	})
}

// GetNotificationStatus - GET /api/v1/notifications/{id}
func (h *Handler) GetNotificationStatus(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	if idStr == "" {
		http.Error(w, "Missing notification ID in path", http.StatusBadRequest)
		return
	}

	notifID, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid notification ID format", http.StatusBadRequest)
		return
	}

	notification, err := h.notificationService.GetNotificationStatus(r.Context(), notifID)
	if err != nil {
		http.Error(w, "Failed to get status: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if notification == nil {
		http.Error(w, "Notification not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notification)
}
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
func (h *Handler) Ready(w http.ResponseWriter, r *http.Request){
	if err := h.notificationService.Health(r.Context()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Ready"))
}
