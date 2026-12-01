package handler

import (
	"net/http"
	"strings"

	"github.com/Reve1io/quality-control-system/internal/auth"
	"github.com/Reve1io/quality-control-system/internal/config"
)

func RequiredAuth(cfg config.Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		headerToken := strings.Fields(request.Header.Get("Authorization"))
		if len(headerToken) != 2 {
			WriteJSON(response, "error", "required header 'Authorization' is missing", http.StatusUnauthorized)
			return
		}

		token := headerToken[1]
		schema := headerToken[0]

		if !strings.EqualFold(schema, "bearer") {
			WriteJSON(response, "error", "token does not contain the Bearer scheme", http.StatusUnauthorized)
			return
		}

		claims, err := auth.ParseToken([]byte(cfg.JWTSecret), token, cfg.IssuerSecret)
		if err != nil {
			WriteJSON(response, "error", "token invalid", http.StatusUnauthorized)
			return
		}

		ctx := auth.WithValue(request.Context(), *claims)

		next.ServeHTTP(response, request.WithContext(ctx))
	})
}

func RequiredRole(next http.Handler, roles []string) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		ctx := request.Context()

		claims, ok := auth.ClaimsFromContext(ctx)
		if !ok {
			WriteJSON(response, "error", "token claims is empty", http.StatusUnauthorized)
			return
		}

		for _, role := range roles {
			if claims.Role == role {
				next.ServeHTTP(response, request)
				return
			}
		}
		WriteJSON(response, "error", "insufficient permissions", http.StatusForbidden)
	})
}
