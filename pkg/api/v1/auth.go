package v1

import (
	"encoding/json"
	"net/http"
	"taskmanager/pkg/service"

	"github.com/go-faster/errors"
)

func (a *Api) Register(w http.ResponseWriter, r *http.Request) {
	var req service.UserRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Email == "" || len(req.Password) < 6 {
		http.Error(w, "invalid input: email is required and password must be >= 6 chars", http.StatusBadRequest)
		return
	}

	id, err := a.authService.Register(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrUserExists) {
			http.Error(w, err.Error(), http.StatusConflict)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":      id,
		"message": "user registered successfully",
	})
}

func (a *Api) Login(w http.ResponseWriter, r *http.Request) {
	var req service.UserLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if req.Email == "" || req.Password == "" {
		http.Error(w, "email and password are required", http.StatusBadRequest)
		return
	}

	token, err := a.authService.Login(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"token": token,
	})
}
