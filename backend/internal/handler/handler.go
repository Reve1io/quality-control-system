package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/Reve1io/quality-control-system/internal/config"
	"github.com/Reve1io/quality-control-system/internal/model"
	"github.com/Reve1io/quality-control-system/internal/repository"
	"github.com/Reve1io/quality-control-system/internal/service"
)

type Handler struct {
	service    *service.Service
	repository repository.UserRepository
	cfg        config.Config
}

func NewHandler(service *service.Service, repository repository.UserRepository, cfg config.Config) http.Handler {
	handler := &Handler{service: service, repository: repository, cfg: cfg}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", handler.healthLive)
	mux.HandleFunc("GET /health/ready", handler.healthReady)
	mux.HandleFunc("POST /api/v1/login", handler.login)
	return logging(mux)
}

func (h *Handler) healthLive(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, "status", "ok", http.StatusOK)
}

func (h *Handler) healthReady(response http.ResponseWriter, request *http.Request) {
	ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
	defer cancel()

	err := h.repository.Ping(ctx)

	if err != nil {
		writeJSON(response, "error", "database unavailable", http.StatusServiceUnavailable)
	} else {
		writeJSON(response, "status", "ok", http.StatusOK)
	}
}

func (h *Handler) login(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writeJSON(response, "error", "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var parameters model.LoginRequest

	bodyBytes := request.Body

	err := json.NewDecoder(bodyBytes).Decode(&parameters)
	if err != nil {
		writeJSON(response, "error", "failed decode login parameters", http.StatusBadRequest)
		return
	}

	username := parameters.Login
	password := parameters.Password

	if username == "" || password == "" {
		writeJSON(response, "error", "invalid login or password", http.StatusBadRequest)
		return
	}

	token, err := h.service.Authenticate(username, password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidValue):
			writeJSON(response, "error", err.Error(), http.StatusUnauthorized)
		case errors.Is(err, service.ErrUserNotFound):
			writeJSON(response, "error", err.Error(), http.StatusUnauthorized)
		case errors.Is(err, service.ErrGenerateToken):
			writeJSON(response, "error", err.Error(), http.StatusInternalServerError)
		case errors.Is(err, repository.ErrConnectionWithDB):
			writeJSON(response, "error", err.Error(), http.StatusInternalServerError)
		case errors.Is(err, repository.ErrGetUserAtDB):
			writeJSON(response, "error", err.Error(), http.StatusInternalServerError)
		default:
			writeJSON(response, "error", "unknow internal error", http.StatusInternalServerError)
		}
	} else {
		writeJSON(response, "success", token, http.StatusOK)
	}
}

func writeJSON(response http.ResponseWriter, status, message string, code int) {
	statusValue := map[string]string{}
	statusValue[status] = message
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(code)
	if err := json.NewEncoder(response).Encode(statusValue); err != nil {
		log.Printf("write response: %v", err)
	}
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		log.Printf("%s %s", request.Method, request.URL.Path)
		next.ServeHTTP(response, request)
	})
}
