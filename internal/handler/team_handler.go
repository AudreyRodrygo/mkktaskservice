package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
	"github.com/Audrey_Rodrygo/mkktaskservice/internal/middleware"
	"github.com/Audrey_Rodrygo/mkktaskservice/internal/service"
	"github.com/Audrey_Rodrygo/mkktaskservice/pkg/httpx"
)

type TeamHandler struct {
	teams    *service.TeamService
	validate *validator.Validate
}

func NewTeamHandler(teams *service.TeamService, validate *validator.Validate) *TeamHandler {
	return &TeamHandler{teams: teams, validate: validate}
}

func (h *TeamHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, fmt.Errorf("decode body: %w", domain.ErrInvalidInput))
		return
	}
	if err := h.validate.Struct(req); err != nil {
		httpx.WriteError(w, fmt.Errorf("validate: %w", domain.ErrInvalidInput))
		return
	}

	team, err := h.teams.Create(r.Context(), middleware.UserID(r.Context()), req.Name)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, teamResponse{
		ID: team.ID, Name: team.Name, Role: string(domain.RoleOwner),
	})
}

func (h *TeamHandler) List(w http.ResponseWriter, r *http.Request) {
	teams, err := h.teams.ListMine(r.Context(), middleware.UserID(r.Context()))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	resp := make([]teamResponse, 0, len(teams))
	for _, t := range teams {
		resp = append(resp, teamResponse{ID: t.ID, Name: t.Name, Role: string(t.Role)})
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

func (h *TeamHandler) Invite(w http.ResponseWriter, r *http.Request) {
	teamID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.WriteError(w, fmt.Errorf("team id: %w", domain.ErrInvalidInput))
		return
	}

	var req inviteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, fmt.Errorf("decode body: %w", domain.ErrInvalidInput))
		return
	}
	if err := h.validate.Struct(req); err != nil {
		httpx.WriteError(w, fmt.Errorf("validate: %w", domain.ErrInvalidInput))
		return
	}

	err = h.teams.Invite(r.Context(), middleware.UserID(r.Context()), teamID, req.Email, domain.Role(req.Role))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, map[string]string{"status": "invited"})
}
