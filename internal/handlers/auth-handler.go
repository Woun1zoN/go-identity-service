package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Woun1zoN/go-identity-service/internal/error_handling"
	"github.com/Woun1zoN/go-identity-service/internal/models"
	"github.com/Woun1zoN/go-identity-service/internal/service"

	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	Service  *service.Service
	Validate *validator.Validate
}

func NewHandler(service *service.Service, validate *validator.Validate) *Handler {
	return &Handler{
		Service:  service,
		Validate: validate,
	}
}

func (h *Handler) Registration(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	defer r.Body.Close()

	ctx := r.Context()

	var input models.UserRequest
	if err := json.NewDecoder(r.Body).Decode(&input); errorhandling.HTTPErrors(w, err, chiMiddleware.GetReqID(ctx)) {
		return
	}

	if err := h.Validate.Struct(input); errorhandling.HTTPErrors(w, err, chiMiddleware.GetReqID(ctx)) {
		return
	}

	response, err := h.Service.RegisterUser(r.Context(), input.Email, input.Password)
	if errorhandling.HTTPErrors(w, err, chiMiddleware.GetReqID(ctx)) {
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(response)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	defer r.Body.Close()

	ctx := r.Context()

	var input models.UserRequest
	if err := json.NewDecoder(r.Body).Decode(&input); errorhandling.HTTPErrors(w, err, chiMiddleware.GetReqID(ctx)) {
		return
	}

	if err := h.Validate.Struct(input); errorhandling.HTTPErrors(w, err, chiMiddleware.GetReqID(ctx)) {
		return
	}

	response, err := h.Service.Login(r.Context(), input.Email, input.Password)
	if errorhandling.HTTPErrors(w, err, chiMiddleware.GetReqID(ctx)) {
		return
	}

	_ = json.NewEncoder(w).Encode(response)
}
