package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"tasks-api/internal/models"
	"tasks-api/internal/storage"
)

type Handler struct{ Store storage.Storage }

func New(s storage.Storage) *Handler { return &Handler{Store: s} }

type ErrorBody struct {
	Error ErrorDetails `json:"error"`
}

type ErrorDetails struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// /tasks (GET, POST)
func (h *Handler) TasksCollection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.ListTasks(w, r)
	case http.MethodPost:
		h.CreateTask(w, r)
	default:
		writeMethodNotAllowed(w, http.MethodGet, http.MethodPost)
	}
}

// /tasks/{id} (GET, PUT, DELETE)
func (h *Handler) TaskItem(w http.ResponseWriter, r *http.Request) {
	id, ok := parseTaskID(r.URL.Path)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "not_found", "resource not found")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.GetTask(w, r, id)
	case http.MethodPut:
		h.UpdateTask(w, r, id)
	case http.MethodDelete:
		h.DeleteTask(w, r, id)
	default:
		writeMethodNotAllowed(w, http.MethodGet, http.MethodPut, http.MethodDelete)
	}
}

func (h *Handler) ListTasks(w http.ResponseWriter, _ *http.Request) {
	tasks := h.Store.List()
	writeJSON(w, http.StatusOK, tasks)
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	task, err := decodeTaskFromBody(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid JSON body")
		return
	}
	if strings.TrimSpace(task.Title) == "" {
		writeJSONError(w, http.StatusBadRequest, "validation_error", "title is required")
		return
	}

	created, err := h.Store.Create(task)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "internal_error", "failed to create task")
		return
	}

	w.Header().Set("Location", "/tasks/"+strconv.Itoa(created.ID))
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) GetTask(w http.ResponseWriter, _ *http.Request, id int) {
	task, ok := h.Store.Get(id)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "task_not_found", "task not found")
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request, id int) {
	task, err := decodeTaskFromBody(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid JSON body")
		return
	}
	if strings.TrimSpace(task.Title) == "" {
		writeJSONError(w, http.StatusBadRequest, "validation_error", "title is required")
		return
	}

	updated, err := h.Store.Update(id, task)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "task_not_found", "task not found")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) DeleteTask(w http.ResponseWriter, _ *http.Request, id int) {
	if err := h.Store.Delete(id); err != nil {
		writeJSONError(w, http.StatusNotFound, "task_not_found", "task not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func parseTaskID(path string) (int, bool) {
	const prefix = "/tasks/"
	if !strings.HasPrefix(path, prefix) {
		return 0, false
	}

	idPart := strings.TrimPrefix(path, prefix)
	if idPart == "" || strings.Contains(idPart, "/") {
		return 0, false
	}

	id, err := strconv.Atoi(idPart)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func writeMethodNotAllowed(w http.ResponseWriter, allowedMethods ...string) {
	w.Header().Set("Allow", strings.Join(allowedMethods, ", "))
	writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeJSONError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, ErrorBody{
		Error: ErrorDetails{
			Code:    code,
			Message: message,
		},
	})
}

func decodeTaskFromBody(body io.ReadCloser) (models.Task, error) {
	defer body.Close()

	var task models.Task
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&task); err != nil {
		return models.Task{}, err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return models.Task{}, errors.New("body must contain only one JSON object")
	}
	return task, nil
}
