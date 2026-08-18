package middleware

import (
	"context"
	"net/http"

	"lostfound/internal/httpx"
	"lostfound/internal/model"
)

// contextKey 用于在请求上下文中存储当前用户。
type contextKey string

const userKey contextKey = "auth.user"

// WithUser 将用户注入请求上下文。
func WithUser(r *http.Request, u *model.User) *http.Request {
	ctx := context.WithValue(r.Context(), userKey, u)
	return r.WithContext(ctx)
}

// AdminOnly 要求当前请求用户为管理员，否则 403。
func AdminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := CurrentUser(r)
		if u == nil || u.Role != model.RoleAdmin {
			httpx.Error(w, model.Forbidden("admin role required"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Authenticate 解析并注入当前用户；核心版本以请求头 X-User-Role 标识身份。
func Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role := model.Role(r.Header.Get("X-User-Role"))
		if role == "" {
			role = model.RoleUser
		}
		if role != model.RoleUser && role != model.RoleAdmin {
			httpx.Error(w, model.Unauthorized("invalid role"))
			return
		}
		id := int64(2)
		if role == model.RoleAdmin {
			id = 1
		}
		u := &model.User{ID: id, Role: role}
		next.ServeHTTP(w, WithUser(r, u))
	})
}

// CurrentUser 返回上下文中的用户。
func CurrentUser(r *http.Request) *model.User {
	u, ok := r.Context().Value(userKey).(*model.User)
	if !ok {
		return nil
	}
	return u
}
