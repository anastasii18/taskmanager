package v1

import (
	"encoding/json"
	"net/http"
	"strconv"
	"taskmanager/pkg/db"
	"taskmanager/pkg/service"

	"github.com/go-chi/chi/v5"
)

func (a *Api) CreateTask(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int64)

	var req service.CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	taskID, err := a.taskService.CreateTask(r.Context(), userID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{"id": taskID})
}

func (a *Api) GetTasks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter := db.TaskFilter{}

	if tid := query.Get("team_id"); tid != "" {
		if v, err := strconv.ParseInt(tid, 10, 64); err == nil {
			filter.TeamID = &v
		}
	}
	if st := query.Get("status"); st != "" {
		filter.Status = &st
	}

	// Пагинация
	limit, _ := strconv.ParseUint(query.Get("limit"), 10, 64)
	if limit == 0 {
		limit = 10
	}
	filter.Limit = limit

	offset, _ := strconv.ParseUint(query.Get("offset"), 10, 64)
	filter.Offset = offset

	tasks, err := a.taskService.GetTasks(r.Context(), filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if tasks == nil {
		tasks = make([]db.TaskRow, 0)
	}
	json.NewEncoder(w).Encode(tasks)
}

func (a *Api) UpdateTask(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int64)
	taskIDStr := chi.URLParam(r, "id")
	taskID, _ := strconv.ParseInt(taskIDStr, 10, 64)

	var req service.UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err := a.taskService.UpdateTask(r.Context(), taskID, userID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (a *Api) GetTaskHistory(w http.ResponseWriter, r *http.Request) {
	taskIDStr := chi.URLParam(r, "id")
	taskID, err := strconv.ParseInt(taskIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid task ID", http.StatusBadRequest)
		return
	}

	history, err := a.taskService.GetHistory(r.Context(), taskID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if history == nil {
		history = make([]db.TaskHistoryRow, 0)
	}
	json.NewEncoder(w).Encode(history)
}
