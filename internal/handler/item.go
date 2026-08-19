package handler

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"lostfound/internal/httpx"
	"lostfound/internal/middleware"
	"lostfound/internal/model"
	"lostfound/internal/repository"
	"lostfound/internal/service"
)

// ItemHandler 处理物品相关路由。
type ItemHandler struct {
	items *service.ItemService
	v     *service.Validator
}

func NewItemHandler(items *service.ItemService, v *service.Validator) *ItemHandler {
	return &ItemHandler{items: items, v: v}
}

// Create 处理 POST /api/v1/items。
func (h *ItemHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in service.ItemInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.Error(w, model.BadRequest("bad_body", "invalid JSON body", "", nil))
		return
	}
	ct, verr := h.v.ValidateItem(in)
	if verr != nil {
		httpx.Error(w, verr)
		return
	}
	occurredAt, _ := time.Parse(time.RFC3339, in.OccurredAt)

	u := middleware.CurrentUser(r)
	item := &model.Item{
		Type:        in.Type,
		Title:       strings.TrimSpace(in.Title),
		Category:    in.Category,
		Location:    strings.TrimSpace(in.Location),
		OccurredAt:  occurredAt,
		Contact:     strings.TrimSpace(in.Contact),
		ContactType: ct,
		Description: in.Description,
		PublisherID: u.ID,
	}
	created, err := h.items.Create(r.Context(), u.ID, item)
	if err != nil {
		httpx.HandleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, created)
}

// List 处理 GET /api/v1/items。
func (h *ItemHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := buildFilter(q)
	items, total, err := h.items.List(r.Context(), f)
	if err != nil {
		httpx.HandleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"items":     items,
		"total":     total,
		"page":      f.Page,
		"page_size": f.PageSize,
	})
}

// Get 处理 GET /api/v1/items/{id}。
func (h *ItemHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	item, err := h.items.Get(r.Context(), id)
	if err != nil {
		httpx.HandleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, item)
}

// Close 处理 POST /api/v1/items/{id}/close。
func (h *ItemHandler) Close(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	u := middleware.CurrentUser(r)
	item, err := h.items.Close(r.Context(), id, u.ID, in.Reason)
	if err != nil {
		httpx.HandleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, item)
}

func buildFilter(q url.Values) repository.ItemFilter {
	f := repository.ItemFilter{Page: 1, PageSize: 20}
	if v := q.Get("type"); v != "" {
		t := model.ItemType(v)
		f.Type = &t
	}
	if v := q.Get("category"); v != "" {
		f.Category = &v
	}
	if v := q.Get("status"); v != "" {
		s := model.ItemStatus(v)
		f.Status = &s
	}
	if v := q.Get("keyword"); v != "" {
		f.Keyword = &v
	}
	if v := q.Get("location"); v != "" {
		f.Location = &v
	}
	if v := q.Get("from"); v != "" {
		f.From = &v
	}
	if v := q.Get("to"); v != "" {
		f.To = &v
	}
	if v := q.Get("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			f.Page = n
		}
	}
	if v := q.Get("page_size"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			f.PageSize = n
		}
	}
	return f
}
