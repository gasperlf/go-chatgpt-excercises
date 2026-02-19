package handler

import (
	"encoding/json"
	"net/http"
)

type Service interface {
	GetUserNameByID(id string) (string, error)
	GetUserEmailByID(id string) (string, error)
}

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetUserName(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	if isValidID(id) {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	name, err := h.service.GetUserNameByID(id)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	json.NewEncoder(w).Encode(name)
}

func isValidID(id string) bool {
	// Implement your ID validation logic here
	return id == ""
}
