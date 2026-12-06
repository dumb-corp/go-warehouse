package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"

	"go-warehouse/internal/dto"
	"go-warehouse/internal/service"
)

type contextKey struct{}

func PrincipalFromContext(ctx context.Context) (dto.Principal, bool) {
	principal, ok := ctx.Value(contextKey{}).(dto.Principal)
	return principal, ok
}

func UserAuth(auth service.UserAuthenticator, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !found || token == "" {
			http.Error(w, "missing or invalid authorization header", http.StatusUnauthorized)
			return
		}
		principal, err := auth.Authenticate(token)
		if err != nil {
			log.Printf("invalid or expired token: %v", err)
			http.Error(w, "invalid or expired token", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), contextKey{}, principal)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
