package handler

import (
	"net/http"

	"lostfound/internal/httpx"
)

// Health 处理 GET /healthz。
type Health struct{}

func NewHealth() *Health {
	return &Health{}
}

// ServeHTTP 返回健康状态。
func (h *Health) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
