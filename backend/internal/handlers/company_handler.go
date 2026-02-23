package handlers

import (
	"encoding/json"
	"net/http"

	"delivery/internal/repositories"
)

type CreateCompanyRequest struct {
	Name string `json:"name"`
}

func CreateCompany(w http.ResponseWriter, r *http.Request) {
	var req CreateCompanyRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	company := repositories.CreateCompany(req.Name)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(company)
}
