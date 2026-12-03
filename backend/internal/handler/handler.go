package handler

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/Reve1io/quality-control-system/internal/auth"
	"github.com/Reve1io/quality-control-system/internal/config"
	"github.com/Reve1io/quality-control-system/internal/model"
	"github.com/Reve1io/quality-control-system/internal/repository"
	"github.com/Reve1io/quality-control-system/internal/service"
	"github.com/Reve1io/quality-control-system/internal/storage"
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
	mux.Handle("GET /api/v1/me",
		RequiredAuth(handler.cfg,
			RequiredRole(http.HandlerFunc(handler.Me), []string{"administrator", "controller"})))
	mux.Handle("POST /api/v1/inspections",
		RequiredAuth(handler.cfg,
			RequiredRole(http.HandlerFunc(handler.CreateInspection), []string{"controller"})))
	mux.Handle("GET /api/v1/inspections/{id}",
		RequiredAuth(handler.cfg,
			RequiredRole(http.HandlerFunc(handler.GetInspectionByID), []string{"controller"})))
	mux.Handle("GET /api/v1/inspections",
		RequiredAuth(handler.cfg,
			RequiredRole(http.HandlerFunc(handler.GetListInpections), []string{"controller"})))
	mux.Handle("POST /api/v1/inspections/{id}/images/presign",
		RequiredAuth(handler.cfg,
			RequiredRole(http.HandlerFunc(handler.CreateInspectionImage), []string{"controller"})))
	mux.Handle("POST /api/v1/inspections/{inspection_id}/images/{image_id}/complete",
		RequiredAuth(handler.cfg,
			RequiredRole(http.HandlerFunc(handler.CompleteInspectionImage), []string{"controller"})))
	return logging(mux)
}

func (h *Handler) healthLive(response http.ResponseWriter, _ *http.Request) {
	WriteJSON(response, "status", "ok", http.StatusOK)
}

func (h *Handler) healthReady(response http.ResponseWriter, request *http.Request) {
	ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
	defer cancel()

	err := h.repository.Ping(ctx)

	if err != nil {
		WriteJSON(response, "error", "database unavailable", http.StatusServiceUnavailable)
	} else {
		WriteJSON(response, "status", "ok", http.StatusOK)
	}
}

func (h *Handler) login(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		WriteJSON(response, "error", "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var parameters model.LoginRequest

	bodyBytes := request.Body

	err := json.NewDecoder(bodyBytes).Decode(&parameters)
	if err != nil {
		WriteJSON(response, "error", "failed decode login parameters", http.StatusBadRequest)
		return
	}

	username := parameters.Login
	password := parameters.Password

	if username == "" || password == "" {
		WriteJSON(response, "error", "invalid login or password", http.StatusBadRequest)
		return
	}

	token, err := h.service.Authenticate(username, password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidValue):
			WriteJSON(response, "error", err.Error(), http.StatusUnauthorized)
		case errors.Is(err, repository.ErrUserNotFound):
			WriteJSON(response, "error", err.Error(), http.StatusUnauthorized)
		case errors.Is(err, service.ErrGenerateToken):
			WriteJSON(response, "error", err.Error(), http.StatusInternalServerError)
		case errors.Is(err, repository.ErrConnectionWithDB):
			WriteJSON(response, "error", err.Error(), http.StatusInternalServerError)
		case errors.Is(err, repository.ErrGetAtDB):
			WriteJSON(response, "error", err.Error(), http.StatusInternalServerError)
		default:
			WriteJSON(response, "error", "unknow internal error", http.StatusInternalServerError)
		}
	} else {
		WriteJSON(response, "success", token, http.StatusOK)
	}
}

func (h *Handler) Me(response http.ResponseWriter, request *http.Request) {
	ctx := request.Context()

	claims, ok := auth.ClaimsFromContext(ctx)
	if !ok {
		WriteJSON(response, "error", "token invalid", http.StatusUnauthorized)
		return
	}

	user := model.Me{
		ID:       claims.Subject,
		Username: claims.Username,
		Role:     claims.Role,
	}

	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(http.StatusOK)

	err := json.NewEncoder(response).Encode(&user)
	if err != nil {
		log.Printf("failed write user data with err = %v", err)
		return
	}
}

func (h *Handler) CreateInspection(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		WriteJSON(response, "error", "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var inspectionRequest model.InspectionRequest

	err := json.NewDecoder(request.Body).Decode(&inspectionRequest)
	if err != nil {
		log.Printf("failed decode inspection request with error = %v", err)
		WriteJSON(response, "error", "request JSON invalid", http.StatusBadRequest)
		return
	}

	switch {
	case inspectionRequest.ProductType == "":
		WriteJSON(response, "error", service.ErrProductTypeEmpty.Error(), http.StatusBadRequest)
		return
	case inspectionRequest.ProductNumber == "":
		WriteJSON(response, "error", service.ErrProductNumberEmpty.Error(), http.StatusBadRequest)
		return
	case inspectionRequest.Workshop == "":
		WriteJSON(response, "error", service.ErrWorkshopEmpty.Error(), http.StatusBadRequest)
		return
	case inspectionRequest.Operation == "":
		WriteJSON(response, "error", service.ErrOperationEmpty.Error(), http.StatusBadRequest)
		return
	}

	claims, ok := auth.ClaimsFromContext(request.Context())
	if !ok {
		log.Println("failed to parse request context")
		WriteJSON(response, "error", "jwt token invalid", http.StatusUnauthorized)
		return
	}

	var inspection model.Inspection

	inspection, err = h.service.CreateInspection(request.Context(), claims.Subject, inspectionRequest.ProductType, inspectionRequest.ProductNumber, inspectionRequest.Workshop, inspectionRequest.Operation)
	if err != nil {
		log.Printf("failed write new inspection in database with error = %v", err)
		WriteJSON(response, "error", "failed create new inspection", http.StatusInternalServerError)
		return
	}

	if inspection.Status != "CREATED" {
		log.Println("failed to write a new inspection in database without error")
		WriteJSON(response, "error", "failed to create a new inspection for an unknown reason", http.StatusInternalServerError)
		return
	}

	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(http.StatusCreated)

	err = json.NewEncoder(response).Encode(inspection)
	if err != nil {
		log.Printf("failed encode inspection for response with error = %v", err)
		return
	}
}

func (h *Handler) GetInspectionByID(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		WriteJSON(response, "error", "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := request.PathValue("id")

	inspection, err := h.service.GetInspectionByID(request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrInvalidInspectionID):
			WriteJSON(response, "error", err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, repository.ErrInspectionNotFound):
			WriteJSON(response, "error", err.Error(), http.StatusNotFound)
			return
		case errors.Is(err, repository.ErrConnectionWithDB):
			WriteJSON(response, "error", err.Error(), http.StatusInternalServerError)
			return
		default:
			WriteJSON(response, "error", "unknow internal error", http.StatusInternalServerError)
			return
		}
	}

	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(http.StatusOK)

	err = json.NewEncoder(response).Encode(&inspection)
	if err != nil {
		log.Printf("failed encode inspection for response with error = %v", err)
		WriteJSON(response, "error", "failed encode inspection", http.StatusInternalServerError)
	}
}

func (h *Handler) GetListInpections(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		WriteJSON(response, "error", "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	limit, err := strconv.Atoi(request.URL.Query().Get("limit"))
	if err != nil {
		WriteJSON(response, "error", "failed parse parameters url", http.StatusBadRequest)
		return
	}
	offset, err := strconv.Atoi(request.URL.Query().Get("offset"))
	if err != nil {
		WriteJSON(response, "error", "failed parse parameters url", http.StatusBadRequest)
		return
	}

	if limit <= 0 || offset < 0 {
		WriteJSON(response, "error", "invalid value limit or offset", http.StatusBadRequest)
		return
	}

	inspections, err := h.service.GetListInpections(request.Context(), limit, offset)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrInspectionsNotFound):
			WriteJSON(response, "error", err.Error(), http.StatusNotFound)
			return
		case errors.Is(err, repository.ErrInvalidLimitValue):
			WriteJSON(response, "error", err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, repository.ErrInvalidOffsetValue):
			WriteJSON(response, "error", err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, repository.ErrConnectionWithDB):
			WriteJSON(response, "error", err.Error(), http.StatusInternalServerError)
			return
		default:
			WriteJSON(response, "error", "unknow internal error", http.StatusInternalServerError)
			return
		}
	}

	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(http.StatusOK)

	err = json.NewEncoder(response).Encode(&inspections)
	if err != nil {
		log.Printf("failed encode list inspection for response with error = %v", err)
		WriteJSON(response, "error", "failed encode list inspections", http.StatusInternalServerError)
	}
}

func (h *Handler) CreateInspectionImage(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		WriteJSON(response, "error", "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	inspectionID := request.PathValue("id")
	objectKey := "inspections/" + inspectionID + "/" + rand.Text()

	presignRequest := model.PresignRequest{}

	err := json.NewDecoder(request.Body).Decode(&presignRequest)
	if err != nil {
		log.Printf("failed decode inspecrion image request with error = %v", err)
		WriteJSON(response, "error", err.Error(), http.StatusBadRequest)
		return
	}

	mimeType := presignRequest.MimeType
	sizeBytes := presignRequest.SizeBytes

	presignResponse, err := h.service.CreatePresign(request.Context(), inspectionID, objectKey, mimeType, sizeBytes)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrIDIsEmpty):
			WriteJSON(response, "error", err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, repository.ErrObjectKeyIsEmpty):
			WriteJSON(response, "error", err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, repository.ErrMimeTypeIsEmpty):
			WriteJSON(response, "error", err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, repository.ErrInvalidInspectionID):
			WriteJSON(response, "error", err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, service.ErrInvalidMimeType):
			WriteJSON(response, "error", err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, service.ErrInvalidSizeBytes):
			WriteJSON(response, "error", err.Error(), http.StatusBadRequest)
			return
		default:
			WriteJSON(response, "error", "unknow internal error", http.StatusInternalServerError)
			return
		}
	}

	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(http.StatusOK)

	err = json.NewEncoder(response).Encode(&presignResponse)
	if err != nil {
		log.Printf("failed encode inspection image response with error = %v", err)
		WriteJSON(response, "error", "failed encode inspection image response", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) CompleteInspectionImage(response http.ResponseWriter, request *http.Request) {
	inspectionID := request.PathValue("inspection_id")
	imageID := request.PathValue("image_id")

	err := h.service.CompleteInpectionImage(request.Context(), inspectionID, imageID)

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrInvalidInspectionID) ||
			errors.Is(err, repository.ErrInvalidImageID) ||
			errors.Is(err, repository.ErrInvalidEventID) ||
			errors.Is(err, repository.ErrInvalidEventType) ||
			errors.Is(err, repository.ErrEncodingBodyEvent):
			WriteJSON(response, "error", err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, storage.ErrImageNotUploaded):
			WriteJSON(response, "error", err.Error(), http.StatusConflict)
			return
		case errors.Is(err, repository.ErrImageNotFound):
			WriteJSON(response, "error", err.Error(), http.StatusNotFound)
			return
		case errors.Is(err, repository.ErrConnectionWithDB) ||
			errors.Is(err, repository.ErrCreatePhotoUploadedEvent):
			WriteJSON(response, "error", err.Error(), http.StatusInternalServerError)
			return
		default:
			WriteJSON(response, "error", "unknow internal error", http.StatusInternalServerError)
			return
		}
	}

	response.WriteHeader(http.StatusNoContent)
}

func WriteJSON(response http.ResponseWriter, status, message string, code int) {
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
