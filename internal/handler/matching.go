package handler

import (
	"net/http"
	"strconv"
	"time"

	"lostfound/internal/httpx"
	"lostfound/internal/service"
)

// MatchingHandler 处理失物—招领匹配建议路由。
type MatchingHandler struct {
	matching *service.MatchingService
}

func NewMatchingHandler(matching *service.MatchingService) *MatchingHandler {
	return &MatchingHandler{matching: matching}
}

// Suggest 处理 GET /api/v1/items/{id}/matches。
func (h *MatchingHandler) Suggest(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	window := 7 * 24 * time.Hour
	if v := r.URL.Query().Get("window_hours"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			window = time.Duration(n) * time.Hour
		}
	}
	candidates, err := h.matching.Suggest(r.Context(), id, window)
	if err != nil {
		httpx.HandleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"item_id":    id,
		"candidates": candidates,
		"total":      len(candidates),
	})
}
