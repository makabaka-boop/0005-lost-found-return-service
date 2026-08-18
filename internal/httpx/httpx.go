package httpx

import (
	"encoding/json"
	"net/http"
	"strconv"

	"lostfound/internal/model"
)

// ErrorBody 统一错误响应结构。
type ErrorBody struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Field   string      `json:"field"`
	Details interface{} `json:"details"`
}

// WriteJSON 写出 JSON 响应。
func WriteJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Error 将 AppError 转换为统一错误响应。
func Error(w http.ResponseWriter, err *model.AppError) {
	body := ErrorBody{
		Code:    err.Code,
		Message: err.Message,
		Field:   err.Field,
		Details: err.Details,
	}
	WriteJSON(w, int(err.Kind), body)
}

// HandleError 将 error 转换为统一响应；非 AppError 一律按 500 处理。
func HandleError(w http.ResponseWriter, err error) {
	if ae, ok := err.(*model.AppError); ok {
		Error(w, ae)
		return
	}
	Error(w, model.Internal())
}

// PathID 解析路径参数中的整数 ID，失败时返回 400。
func PathID(w http.ResponseWriter, r *http.Request, key string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(key), 10, 64)
	if err != nil || id <= 0 {
		Error(w, model.BadRequest("invalid_id", "invalid "+key, key, nil))
		return 0, false
	}
	return id, true
}
