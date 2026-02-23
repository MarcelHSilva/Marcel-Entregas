package handlers

import (
	"encoding/json"
	"net/http"

	"delivery/internal/repositories"
)

type CreateMotoboyRequest struct {
	Name string `json:"name"`
}

func CreateMotoboy(w http.ResponseWriter, r *http.Request) {
	var req CreateMotoboyRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	motoboy := repositories.CreateMotoboy(req.Name)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(motoboy)
}
