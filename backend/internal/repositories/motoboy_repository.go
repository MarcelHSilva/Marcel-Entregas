package repositories

import "delivery/internal/models"

var motoboys []models.Motoboy
var motoboyID = 1

func CreateMotoboy(name string) models.Motoboy {
	motoboy := models.Motoboy{
		ID:      motoboyID,
		Name:    name,
		Balance: 0,
	}
	motoboyID++
	motoboys = append(motoboys, motoboy)
	return motoboy
}

func GetMotoboyByID(id int) *models.Motoboy {
	for i := range motoboys {
		if motoboys[i].ID == id {
			return &motoboys[i]
		}
	}
	return nil
}
