package repositories

import "delivery/internal/models"

var companies []models.Company
var companyID = 1

func CreateCompany(name string) models.Company {
	company := models.Company{
		ID:      companyID,
		Name:    name,
		Balance: 0,
	}
	companyID++
	companies = append(companies, company)
	return company
}

func GetCompanyByID(id int) *models.Company {
	for i := range companies {
		if companies[i].ID == id {
			return &companies[i]
		}
	}
	return nil
}
