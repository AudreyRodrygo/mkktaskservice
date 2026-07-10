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

type TaskHandler struct {
	tasks    *service.TaskService
	validate *validator.Validate
}

func NewTaskHandler(tasks *service.TaskService, validate *validator.Validate) *TaskHandler {
	return &TaskHandler{tasks: tasks, validate: validate}
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, fmt.Errorf("decode body: %w", domain.ErrInvalidInput))
		return
	}
	if err := h.validate.Struct(req); err != nil {
		httpx.WriteError(w, fmt.Errorf("validate: %w", domain.ErrInvalidInput))
		return
	}

	t, err := h.tasks.Create(r.Context(), middleware.UserID(r.Context()),
		req.TeamID, req.Title, req.Description, req.Priority, req.AssigneeID)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, toTaskResponse(t))
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	teamID, err := strconv.ParseInt(q.Get("team_id"), 10, 64)
	if err != nil {
		httpx.WriteError(w, fmt.Errorf("team_id is required: %w", domain.ErrInvalidInput))
		return
	}

	f := domain.TaskFilter{TeamID: teamID, Page: 1, PageSize: 20}

	if s := q.Get("status"); s != "" {
		if s != domain.TaskStatusTodo && s != domain.TaskStatusInProgress && s != domain.TaskStatusDone {
			httpx.WriteError(w, fmt.Errorf("bad status: %w", domain.ErrInvalidInput))
			return
		}
		f.Status = &s
	}
	if a := q.Get("assignee_id"); a != "" {
		id, err := strconv.ParseInt(a, 10, 64)
		if err != nil {
			httpx.WriteError(w, fmt.Errorf("bad assignee_id: %w", domain.ErrInvalidInput))
			return
		}
		f.AssigneeID = &id
	}
	if p := q.Get("page"); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			f.Page = n
		}
	}
	if ps := q.Get("page_size"); ps != "" {
		if n, err := strconv.Atoi(ps); err == nil && n > 0 {
			f.PageSize = n
		}
	}
	if f.PageSize > 100 { // защита от огромных страниц
		f.PageSize = 100
	}

	tasks, total, err := h.tasks.List(r.Context(), middleware.UserID(r.Context()), f)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	items := make([]taskResponse, 0, len(tasks))
	for i := range tasks {
		items = append(items, toTaskResponse(&tasks[i]))
	}
	httpx.WriteJSON(w, http.StatusOK, taskListResponse{
		Items: items, Total: total, Page: f.Page, PageSize: f.PageSize,
	})
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.WriteError(w, fmt.Errorf("task id: %w", domain.ErrInvalidInput))
		return
	}

	var req updateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, fmt.Errorf("decode body: %w", domain.ErrInvalidInput))
		return
	}
	if err := h.validate.Struct(req); err != nil {
		httpx.WriteError(w, fmt.Errorf("validate: %w", domain.ErrInvalidInput))
		return
	}

	t, err := h.tasks.Update(r.Context(), middleware.UserID(r.Context()), taskID, service.TaskUpdate{
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
		Priority:    req.Priority,
		AssigneeID:  req.AssigneeID,
	})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, toTaskResponse(t))
}

func (h *TaskHandler) History(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.WriteError(w, fmt.Errorf("task id: %w", domain.ErrInvalidInput))
		return
	}

	items, err := h.tasks.History(r.Context(), middleware.UserID(r.Context()), taskID)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	resp := make([]historyResponse, 0, len(items))
	for _, hi := range items {
		resp = append(resp, historyResponse{
			ID: hi.ID, TaskID: hi.TaskID, ChangedBy: hi.ChangedBy,
			Field: hi.FieldChanged, OldValue: hi.OldValue, NewValue: hi.NewValue,
			ChangedAt: hi.ChangedAt,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

func (h *TaskHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.WriteError(w, fmt.Errorf("task id: %w", domain.ErrInvalidInput))
		return
	}

	var req commentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, fmt.Errorf("decode body: %w", domain.ErrInvalidInput))
		return
	}
	if err := h.validate.Struct(req); err != nil {
		httpx.WriteError(w, fmt.Errorf("validate: %w", domain.ErrInvalidInput))
		return
	}

	c, err := h.tasks.AddComment(r.Context(), middleware.UserID(r.Context()), taskID, req.Content)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, commentResponse{
		ID: c.ID, TaskID: c.TaskID, UserID: c.UserID, Content: c.Content, CreatedAt: c.CreatedAt,
	})
}

func (h *TaskHandler) ListComments(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.WriteError(w, fmt.Errorf("task id: %w", domain.ErrInvalidInput))
		return
	}

	page, pageSize := 1, 20
	if p := r.URL.Query().Get("page"); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			page = n
		}
	}
	if ps := r.URL.Query().Get("page_size"); ps != "" {
		if n, err := strconv.Atoi(ps); err == nil && n > 0 && n <= 100 {
			pageSize = n
		}
	}

	comments, err := h.tasks.ListComments(r.Context(), middleware.UserID(r.Context()), taskID, page, pageSize)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	resp := make([]commentResponse, 0, len(comments))
	for _, c := range comments {
		resp = append(resp, commentResponse{
			ID: c.ID, TaskID: c.TaskID, UserID: c.UserID, Content: c.Content, CreatedAt: c.CreatedAt,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}
