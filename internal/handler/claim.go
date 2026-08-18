package handler

import (
	"encoding/json"
	"net/http"

	"lostfound/internal/httpx"
	"lostfound/internal/middleware"
	"lostfound/internal/model"
	"lostfound/internal/service"
)

// ClaimHandler 处理认领相关路由。
type ClaimHandler struct {
	claims *service.ClaimService
}

func NewClaimHandler(claims *service.ClaimService) *ClaimHandler {
	return &ClaimHandler{claims: claims}
}

// Submit 处理 POST /api/v1/items/{id}/claims。
func (h *ClaimHandler) Submit(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Description string `json:"description"`
		Proof       string `json:"proof"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.Error(w, model.BadRequest("bad_body", "invalid JSON body", "", nil))
		return
	}
	if in.Description == "" {
		httpx.Error(w, model.BadRequest("invalid_description", "description must not be empty", "description", nil))
		return
	}
	u := middleware.CurrentUser(r)
	claim, item, err := h.claims.Submit(r.Context(), id, u.ID, in.Description, in.Proof)
	if err != nil {
		httpx.HandleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]interface{}{
		"claim": claim,
		"item":  item,
	})
}

// Verify 处理 POST /api/v1/claims/{id}/verify。
func (h *ClaimHandler) Verify(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Approved bool   `json:"approved"`
		Reason   string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.Error(w, model.BadRequest("bad_body", "invalid JSON body", "", nil))
		return
	}
	u := middleware.CurrentUser(r)
	claim, item, err := h.claims.Verify(r.Context(), id, u.ID, in.Approved, in.Reason)
	if err != nil {
		httpx.HandleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"claim": claim,
		"item":  item,
	})
}

// Return 处理 POST /api/v1/items/{id}/return。
func (h *ClaimHandler) Return(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	u := middleware.CurrentUser(r)
	item, err := h.claims.Return(r.Context(), id, u.ID, in.Reason)
	if err != nil {
		httpx.HandleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, item)
}

// StatusLogs 处理 GET /api/v1/items/{id}/status-logs。
func (h *ClaimHandler) StatusLogs(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	logs, err := h.claims.StatusLogs(r.Context(), id)
	if err != nil {
		httpx.HandleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, logs)
}
