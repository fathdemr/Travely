package TravelyService

import (
	"travely/models"

	"gorm.io/gorm"
)

// CreateRoute : Transaction oluştururak db'ye route tablosunu oluşturur. Gerekirse hataları geri döner. Veri bütünlüğünü koruyarak kayıt işlemini gerçekleştirir.
func (s *TravelyService) CreateRoute(route *models.Route) (resp models.BaseServiceResponse) {

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		route.ProfileID = s.Actor.ID
		route.SetCreatedUser(s.Actor.ID, s.Actor.FullName, s.Actor.ClientIP)

		if err := tx.Create(route).Error; err != nil {
			return err
		}

		for i := range route.Transports {
			route.Transports[i].RouteID = route.ID
		}

		if len(route.Transports) > 0 {
			if err := tx.Create(&route.Transports).Error; err != nil {
				return err
			}
		}

		for i := range route.Places {
			route.Places[i].RouteID = route.ID
		}

		if len(route.Places) > 0 {
			if err := tx.Create(&route.Places).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		resp.SetBaseResponse(false, err.Error(), "5001", nil)
	}

	resp.SetBaseResponse(true, "Create Route succes", "5002", nil)
	return
}
