package middleware

import (
	"context"
	"net/http"
	"strings"

	jplatform "github.com/69x420/mirea-magister-sem1-tip/pr10/internal/platform/jwt"
)

type ctxKey int

const ctxClaimsKey ctxKey = iota

type TokenParser interface {
	Parse(tokenStr string, wantTyp string) (*jplatform.Claims, error)
}

// AuthN — JWT-аутентификация: достаёт Bearer-токен, валидирует, кладёт клеймы в context.
func AuthN(v TokenParser) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if h == "" || !strings.HasPrefix(h, "Bearer ") {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			raw := strings.TrimPrefix(h, "Bearer ")
			claims, err := v.Parse(raw, "access")
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), ctxClaimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ClaimsFrom достаёт клеймы из context (кладутся в AuthN).
func ClaimsFrom(ctx context.Context) (*jplatform.Claims, bool) {
	c, ok := ctx.Value(ctxClaimsKey).(*jplatform.Claims)
	return c, ok
}
