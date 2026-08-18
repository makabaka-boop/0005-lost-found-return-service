package handler

import (
	"net/http"

	"lostfound/internal/httpx"
	"lostfound/internal/service"
)

// StatsHandler 处理统计报表相关路由。
type StatsHandler struct {
	stats *service.StatsService
}

func NewStatsHandler(stats *service.StatsService) *StatsHandler {
	return &StatsHandler{stats: stats}
}

// Report 处理 GET /api/v1/admin/stats?dimension=category|status|date。
func (h *StatsHandler) Report(w http.ResponseWriter, r *http.Request) {
	dimension := service.StatsDimension(r.URL.Query().Get("dimension"))
	result, err := h.stats.Report(r.Context(), dimension)
	if err != nil {
		httpx.HandleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}
