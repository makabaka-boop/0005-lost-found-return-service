package handler

import (
	"net/http"
	"strconv"

	"lostfound/internal/httpx"
	"lostfound/internal/middleware"
	"lostfound/internal/service"
)

// NotificationHandler 处理站内通知相关路由。
type NotificationHandler struct {
	notifications *service.NotificationService
}

func NewNotificationHandler(notifications *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notifications: notifications}
}

// List 处理 GET /api/v1/notifications。
func (h *NotificationHandler) List(w http.ResponseWriter, r *http.Request) {
	limit := 20
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	u := middleware.CurrentUser(r)
	ns, unread, err := h.notifications.List(r.Context(), u.ID, limit)
	if err != nil {
		httpx.HandleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"notifications": ns,
		"unread":        unread,
	})
}

// MarkAllRead 处理 POST /api/v1/notifications/read-all。
func (h *NotificationHandler) MarkAllRead(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r)
	n, err := h.notifications.MarkAllRead(r.Context(), u.ID)
	if err != nil {
		httpx.HandleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]interface{}{"marked": n})
}
