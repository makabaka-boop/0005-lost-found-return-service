package model

import (
	"fmt"
	"net/http"
)

// Kind 表示错误类别，映射到 HTTP 状态码。
type Kind int

const (
	KindBadRequest    Kind = http.StatusBadRequest
	KindUnauthorized  Kind = http.StatusUnauthorized
	KindForbidden     Kind = http.StatusForbidden
	KindNotFound      Kind = http.StatusNotFound
	KindConflict      Kind = http.StatusConflict
	KindUnprocessable Kind = http.StatusUnprocessableEntity
	KindInternal      Kind = http.StatusInternalServerError
)

// AppError 是贯穿 handler/service/repository 的统一业务错误。
type AppError struct {
	Kind    Kind
	Code    string
	Message string
	Field   string
	Details interface{}
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// New 构造业务错误。
func New(kind Kind, code, message, field string, details interface{}) *AppError {
	return &AppError{Kind: kind, Code: code, Message: message, Field: field, Details: details}
}

// BadRequest 表示字段校验失败。
func BadRequest(code, message, field string, details interface{}) *AppError {
	return New(KindBadRequest, code, message, field, details)
}

// Unauthorized 表示未认证。
func Unauthorized(message string) *AppError {
	return New(KindUnauthorized, "unauthorized", message, "", nil)
}

// Forbidden 表示权限不足。
func Forbidden(message string) *AppError {
	return New(KindForbidden, "forbidden", message, "", nil)
}

// NotFound 表示资源不存在。
func NotFound(resource string) *AppError {
	return New(KindNotFound, "not_found", resource+" not found", "", nil)
}

// Conflict 表示状态冲突。
func Conflict(message, field string) *AppError {
	return New(KindConflict, "conflict", message, field, nil)
}

// Unprocessable 表示业务规则失败。
func Unprocessable(message, field string) *AppError {
	return New(KindUnprocessable, "unprocessable", message, field, nil)
}

// Internal 表示内部错误（不向客户端泄露细节）。
func Internal() *AppError {
	return New(KindInternal, "internal", "internal server error", "", nil)
}
