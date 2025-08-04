package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/model/entity"
	"net/http"
	"strings"
)

type RestAppIdCtxKey string

var restAppIdCtxKey RestAppIdCtxKey = "_rest_app_id"

// RestApplicationAuthMiddleware is a placeholder middleware for application authentication
func RestApplicationAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		clientID := r.Header.Get("x-client-id")
		if clientID == "" {
			http.Error(w, `{"success":false,"message":"X-Client-ID not found"}`, http.StatusUnauthorized)
			return
		}

		// Simulate application retrieval
		app := struct {
			ID          int
			IsActive    int
			IsSuspended int
			ServerKey   string
		}{
			ID:          1,
			IsActive:    1,
			IsSuspended: 0,
			ServerKey:   "test-server-key",
		}

		if app.IsActive != 1 || app.IsSuspended != 0 {
			http.Error(w, `{"success":false,"message":"Application not active or suspended"}`, http.StatusForbidden)
			return
		}

		auth := r.Header.Get("authorization")
		if !validateAuthorization(auth, app.ServerKey) {
			http.Error(w, `{"success":false,"message":"Authorization failed"}`, http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), restAppIdCtxKey, app)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func validateAuthorization(auth, serverKey string) bool {
	parts := strings.Split(auth, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return false
	}
	h := sha256.New()
	h.Write([]byte(serverKey))
	return parts[1] == hex.EncodeToString(h.Sum(nil))
}

// GetRestApp retrieves the application from the request context
func GetRestApp(ctx context.Context) (*entity.Application, bool) {
	app, ok := ctx.Value(restAppIdCtxKey).(*entity.Application)
	if ok && app.ID == 0 {
		return app, false
	}
	return app, ok
}
