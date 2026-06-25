package v1

import (
	"encoding/json"
	"net/http"
	"strconv"
	"taskmanager/pkg/db"
	"taskmanager/pkg/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-faster/errors"
)

func (a *Api) CreateTeam(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int64)

	var req service.CreateTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	teamID, err := a.teamService.CreateTeam(r.Context(), userID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":      teamID,
		"message": "team created successfully",
	})
}

func (a *Api) GetTeams(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int64)

	teams, err := a.teamService.GetTeams(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(teams)
}

func (a *Api) InviteUser(w http.ResponseWriter, r *http.Request) {
	inviterID := r.Context().Value(UserIDKey).(int64)

	// Получаем teamID из URL
	teamIDStr := chi.URLParam(r, "id")
	teamID, err := strconv.ParseInt(teamIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid team ID", http.StatusBadRequest)
		return
	}

	var req service.InviteUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = a.teamService.InviteUser(r.Context(), teamID, inviterID, req)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrPermissionDenied) {
			status = http.StatusForbidden
		} else if errors.Is(err, db.ErrUserNotFound) {
			status = http.StatusNotFound
		}
		http.Error(w, err.Error(), status)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "user invited successfully",
	})
}
