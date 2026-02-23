package repositories

import (
	"errors"
	"sync"
	"time"

	"delivery/internal/models"
)

var (
	deliveries []models.Delivery
	mutex      sync.Mutex
	idCounter  = 1
)

func CreateDelivery(companyID int, value float64) models.Delivery {
	mutex.Lock()
	defer mutex.Unlock()

	delivery := models.Delivery{
		ID:        idCounter,
		CompanyID: companyID,
		Value:     value,
		Status:    "open",
		CreatedAt: time.Now(),
	}

	idCounter++
	deliveries = append(deliveries, delivery)

	return delivery
}

func GetAllDeliveries() []models.Delivery {
	return deliveries
}

func GetDeliveryByID(id int) (*models.Delivery, error) {
	for i := range deliveries {
		if deliveries[i].ID == id {
			return &deliveries[i], nil
		}
	}
	return nil, errors.New("entrega não encontrada")
}
