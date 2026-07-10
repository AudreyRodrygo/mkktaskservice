package handler

import (
	"net/http"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/middleware"
	"github.com/Audrey_Rodrygo/mkktaskservice/internal/service"
	"github.com/Audrey_Rodrygo/mkktaskservice/pkg/httpx"
)

type StatsHandler struct {
	stats *service.StatsService
}

func NewStatsHandler(stats *service.StatsService) *StatsHandler {
	return &StatsHandler{stats: stats}
}

func (h *StatsHandler) TeamSummary(w http.ResponseWriter, r *http.Request) {
	items, err := h.stats.TeamSummary(r.Context(), middleware.UserID(r.Context()))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	resp := make([]teamSummaryResponse, 0, len(items))
	for _, s := range items {
		resp = append(resp, teamSummaryResponse{
			TeamID: s.TeamID, TeamName: s.TeamName,
			Members: s.Members, DoneLast7Days: s.DoneLast7Days,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

func (h *StatsHandler) TopCreators(w http.ResponseWriter, r *http.Request) {
	items, err := h.stats.TopCreators(r.Context(), middleware.UserID(r.Context()))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	resp := make([]topCreatorResponse, 0, len(items))
	for _, c := range items {
		resp = append(resp, topCreatorResponse{
			TeamID: c.TeamID, TeamName: c.TeamName, UserID: c.UserID,
			UserName: c.UserName, TasksCreated: c.TasksCreated, Rank: c.Rank,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

func (h *StatsHandler) InvalidAssignees(w http.ResponseWriter, r *http.Request) {
	items, err := h.stats.InvalidAssignees(r.Context(), middleware.UserID(r.Context()))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	resp := make([]invalidAssigneeResponse, 0, len(items))
	for _, v := range items {
		resp = append(resp, invalidAssigneeResponse{
			TaskID: v.TaskID, Title: v.Title, TeamID: v.TeamID, AssigneeID: v.AssigneeID,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}
