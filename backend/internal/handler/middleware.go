package handler

import (
	"net/http"
	"strings"

	"github.com/Reve1io/quality-control-system/internal/auth"
)

func (h Handler) RequiredAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		headerToken := strings.Fields(request.Header.Get("Authorization"))
		token := headerToken[1]
		schema := headerToken[0]

		if token == "" || schema == "" {
			writeJSON(response, "error", "required header 'Authorization' is missing", http.StatusUnauthorized)
			return
		}

		if !strings.EqualFold(schema, "bearer") {
			writeJSON(response, "error", "token does not contain the Bearer scheme", http.StatusUnauthorized)
			return
		}

		_, err := auth.ParseToken([]byte(h.cfg.JWTSecret), token, h.cfg.IssuerSecret)
		if err != nil {
			writeJSON(response, "error", "token invalid", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(response, request)
	})
}
