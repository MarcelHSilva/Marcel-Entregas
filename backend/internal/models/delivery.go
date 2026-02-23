package models

import (
	"errors"
	"time"
)

/*
   =========================
   STATUS OFICIAIS DO SISTEMA
   =========================
*/

const (
	StatusOpen      = "open"
	StatusAccepted  = "accepted"
	StatusPickedUp  = "picked_up"
	StatusArrived   = "arrived"
	StatusDelivered = "delivered"
	StatusCompleted = "completed"
	StatusCancelled = "cancelled"
)

/*
   =========================
   MODEL DELIVERY
   =========================
*/

type Delivery struct {
	ID        int       `json:"id"`
	CompanyID int       `json:"company_id"`
	Value     float64   `json:"value"`
	Status    string    `json:"status"`
	MotoboyID *int      `json:"motoboy_id"`
	CreatedAt time.Time `json:"created_at"`
}

/*
   =========================
   VALIDAÇÃO DE TRANSIÇÃO
   =========================
*/

func (d *Delivery) CanTransitionTo(newStatus string) error {

	switch d.Status {

	case StatusOpen:
		if newStatus == StatusAccepted || newStatus == StatusCancelled {
			return nil
		}

	case StatusAccepted:
		if newStatus == StatusPickedUp || newStatus == StatusCancelled {
			return nil
		}

	case StatusPickedUp:
		if newStatus == StatusArrived {
			return nil
		}

	case StatusArrived:
		if newStatus == StatusDelivered {
			return nil
		}

	case StatusDelivered:
		if newStatus == StatusCompleted {
			return nil
		}
	}

	return errors.New("transição de status inválida")
}
