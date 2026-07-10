package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
	"github.com/Audrey_Rodrygo/mkktaskservice/internal/service"
	"github.com/Audrey_Rodrygo/mkktaskservice/pkg/httpx"
)

type AuthHandler struct {
	auth     *service.AuthService
	validate *validator.Validate
}

func NewAuthHandler(auth *service.AuthService, validate *validator.Validate) *AuthHandler {
	return &AuthHandler{auth: auth, validate: validate}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, fmt.Errorf("decode body: %w", domain.ErrInvalidInput))
		return
	}
	if err := h.validate.Struct(req); err != nil {
		httpx.WriteError(w, fmt.Errorf("validate: %w", domain.ErrInvalidInput))
		return
	}

	u, err := h.auth.Register(r.Context(), req.Email, req.Password, req.Name)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, userResponse{ID: u.ID, Email: u.Email, Name: u.Name})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, fmt.Errorf("decode body: %w", domain.ErrInvalidInput))
		return
	}
	if err := h.validate.Struct(req); err != nil {
		httpx.WriteError(w, fmt.Errorf("validate: %w", domain.ErrInvalidInput))
		return
	}

	token, err := h.auth.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, loginResponse{Token: token})
}
