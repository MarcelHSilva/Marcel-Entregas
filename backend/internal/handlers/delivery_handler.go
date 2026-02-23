package handlers

import (
	"encoding/json"
	"net/http"

	"delivery/internal/models"
	"delivery/internal/repositories"
)

type CreateDeliveryRequest struct {
	CompanyID int     `json:"company_id"`
	Value     float64 `json:"value"`
}

type UpdateStatusRequest struct {
	DeliveryID int    `json:"delivery_id"`
	MotoboyID  int    `json:"motoboy_id"`
	NewStatus  string `json:"new_status"`
}

/*
=========================
CRIAR ENTREGA
=========================
*/
func CreateDelivery(w http.ResponseWriter, r *http.Request) {
	var req CreateDeliveryRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	delivery := repositories.CreateDelivery(req.CompanyID, req.Value)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(delivery)
}

/*
=========================
LISTAR ENTREGAS
=========================
*/
func ListDeliveries(w http.ResponseWriter, r *http.Request) {
	deliveries := repositories.GetAllDeliveries()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(deliveries)
}

/*
=========================
ATUALIZAR STATUS (MÁQUINA DE ESTADOS)
=========================
*/
func UpdateDeliveryStatus(w http.ResponseWriter, r *http.Request) {

	var req UpdateStatusRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	delivery, err := repositories.GetDeliveryByID(req.DeliveryID)
	if err != nil {
		http.Error(w, "Entrega não encontrada", http.StatusNotFound)
		return
	}

	// Valida transição usando máquina de estados
	if err := delivery.CanTransitionTo(req.NewStatus); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	switch req.NewStatus {

	case models.StatusAccepted:
		if delivery.MotoboyID != nil {
			http.Error(w, "Entrega já aceita", http.StatusBadRequest)
			return
		}
		delivery.MotoboyID = &req.MotoboyID
		delivery.Status = models.StatusAccepted

	case models.StatusCompleted:

		// valida motoboy dono da entrega
		if delivery.MotoboyID == nil || *delivery.MotoboyID != req.MotoboyID {
			http.Error(w, "Motoboy não autorizado", http.StatusForbidden)
			return
		}

		company := repositories.GetCompanyByID(delivery.CompanyID)
		motoboy := repositories.GetMotoboyByID(req.MotoboyID)

		if company == nil || motoboy == nil {
			http.Error(w, "Empresa ou motoboy inválido", http.StatusBadRequest)
			return
		}

		platformFee := delivery.Value * 0.20
		motoboyShare := delivery.Value * 0.80

		company.Balance -= delivery.Value
		motoboy.Balance += motoboyShare

		delivery.Status = models.StatusCompleted

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message":         "Entrega finalizada com sucesso",
			"platform_fee":    platformFee,
			"motoboy_share":   motoboyShare,
			"company_balance": company.Balance,
			"motoboy_balance": motoboy.Balance,
		})
		return

	default:
		// outros status apenas atualizam
		delivery.Status = req.NewStatus
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Status atualizado com sucesso",
		"status":  delivery.Status,
	})
}
