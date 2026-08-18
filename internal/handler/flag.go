package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"lostfound/internal/httpx"
	"lostfound/internal/middleware"
	"lostfound/internal/model"
	"lostfound/internal/service"
)

// FlagHandler 处理举报与审核队列相关路由。
type FlagHandler struct {
	flags *service.FlagService
}

func NewFlagHandler(flags *service.FlagService) *FlagHandler {
	return &FlagHandler{flags: flags}
}

// Submit 处理 POST /api/v1/items/{id}/flags。
func (h *FlagHandler) Submit(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.Error(w, model.BadRequest("bad_body", "invalid JSON body", "", nil))
		return
	}
	u := middleware.CurrentUser(r)
	flag, err := h.flags.Submit(r.Context(), id, u.ID, in.Reason)
	if err != nil {
		httpx.HandleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, flag)
}

// ListPending 处理 GET /api/v1/admin/flags，管理员获取待审核队列。
func (h *FlagHandler) ListPending(w http.ResponseWriter, r *http.Request) {
	limit := 100
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 500 {
			limit = n
		}
	}
	flags, err := h.flags.ListPending(r.Context(), limit)
	if err != nil {
		httpx.HandleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"flags": flags,
		"total": len(flags),
	})
}

// Review 处理 POST /api/v1/admin/flags/{id}/review。
func (h *FlagHandler) Review(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Approved    bool   `json:"approved"`
		Disposition string `json:"disposition"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.Error(w, model.BadRequest("bad_body", "invalid JSON body", "", nil))
		return
	}
	u := middleware.CurrentUser(r)
	flag, err := h.flags.Review(r.Context(), id, u.ID, in.Approved, in.Disposition)
	if err != nil {
		httpx.HandleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, flag)
}

// ReviewBatch 处理 POST /api/v1/admin/flags/review-batch，批量审核举报。
func (h *FlagHandler) ReviewBatch(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Ids         []int64 `json:"ids"`
		Approved    bool    `json:"approved"`
		Disposition string  `json:"disposition"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.Error(w, model.BadRequest("bad_body", "invalid JSON body", "", nil))
		return
	}
	u := middleware.CurrentUser(r)
	processed, err := h.flags.ReviewBatch(r.Context(), u.ID, in.Ids, in.Approved, in.Disposition)
	if err != nil {
		httpx.HandleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]interface{}{"processed": processed})
}
