package TravelyService

import (
	"fmt"
	"travely/models"
)

// CreateRoutePlanning :
func (s *TravelyService) CreateRoutePlanning(routePlanningHeader models.RoutePlanningHeader) (resp models.BaseServiceResponse) {
	if s.Actor.ID != "" {
		routePlanningHeader.ProfileID = s.Actor.ID
	} else {
		resp.SetBaseResponse(false, "session has not found", "50001", nil)
		return
	}
	routePlanningHeader.SetCreatedUser(s.Actor.ID, s.Actor.FullName, s.Actor.ClientIP)
	if err := s.DB.Create(&routePlanningHeader).Error; err != nil {
		resp.SetBaseResponse(false, "Route planning header creation failed", "50002", nil)
		return
	}
	for i, line := range routePlanningHeader.RoutePlanningLines {
		line.RoutePlanningHeaderID = routePlanningHeader.ID
		if err := s.DB.Create(&line).Error; err != nil {
			resp.SetBaseResponse(false, "Route planning line creation failed", "50003", nil)
			return
		}
		routePlanningHeader.RoutePlanningLines[i] = line
	}
	resp.SetBaseResponse(true, "Route create success", "200", routePlanningHeader)
	return
}

func (s *TravelyService) UpdateRoutePlanning(routePlanningHeader models.RoutePlanningHeader) (resp models.BaseServiceResponse) {
	if s.Actor.ID == "" {
		resp.SetBaseResponse(false, "session has not found", "50001", nil)
		return
	}
	routePlanningHeader.SetUpdatedUser(s.Actor.ID, s.Actor.FullName, s.Actor.ClientIP)
	if err := s.DB.Save(&routePlanningHeader).Error; err != nil {
		resp.SetBaseResponse(false, "Route planning header update failed", "50003", nil)
		return
	}
	for i, line := range routePlanningHeader.RoutePlanningLines {
		line.RoutePlanningHeaderID = routePlanningHeader.ID
		if err := s.DB.Save(&line).Error; err != nil {
			resp.SetBaseResponse(false, "Route planning line update failed", "50004", nil)
			return
		}
		routePlanningHeader.RoutePlanningLines[i] = line
	}
	resp.SetBaseResponse(true, "Route create success", "200", routePlanningHeader)
	return
}

func (s *TravelyService) GetMyRoutePlanningListByProfileID() (resp models.BaseServiceResponse) {
	var routePlanningHeader []models.RoutePlanningHeader
	if err := s.DB.Table("route_planning_headers").
		Where("profile_id = ?", s.Actor.ID).
		Find(&routePlanningHeader).Error; err != nil {
		resp.SetBaseResponse(false, "Route planning headers not found", "50001", nil)
		return
	}
	resp.SetBaseResponse(true, "Route planning headers found", "200", routePlanningHeader)
	return
}

func (s *TravelyService) GetRoutePlanningHeaderByID(id uint64) (resp models.BaseServiceResponse) {
	var routePlanningHeader models.RoutePlanningHeader
	if err := s.DB.Table("route_planning_headers").
		Where("id = ?", id).
		First(&routePlanningHeader).Error; err != nil {
		resp.SetBaseResponse(false, "Route planning header not found", "50001", nil)
		return
	}
	s.DB.Table("route_planning_lines").
		Where("route_planning_header_id = ?", id).
		Find(&routePlanningHeader.RoutePlanningLines)
	// TODO Bu kısımda RoutePlanningLines alanının içindeki stay ve activity kısımlarını da doldurmak gerekebilir.
	resp.SetBaseResponse(true, "Route planning headers found", "200", routePlanningHeader)
	return
}

func (s *TravelyService) IsRoutePlanningExistByID(id uint64) (bool, error) {
	var count int64
	err := s.DB.Table("route_planning_headers").Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (s *TravelyService) DeleteRoutePlanningHeaderByID(id uint64) (resp models.BaseServiceResponse) {
	if id == 0 {
		resp.SetBaseResponse(false, "Route planning header id is zero", "50001", nil)
		return
	}

	if isExist, err := s.IsRoutePlanningExistByID(id); err != nil {
		resp.SetBaseResponse(false, "route planning header existence check failed", "50002", nil)
		return
	} else {
		if !isExist {
			resp.SetBaseResponse(false, "Route planning header not found", "50003", nil)
			return
		}
	}

	// TODO Bu kısımda route planning içindeki verilerin de silinmesi gerekebilir.
	err := s.DeleteRoutePlanningLinesByHeaderID(id)
	if err != nil {
		resp.SetBaseResponse(false, "Route planning line deletion failed", "50004", nil)
		return
	}

	routePlanningHeader := models.RoutePlanningHeader{ID: id}
	err = s.DB.Delete(&routePlanningHeader).Error
	if err != nil {
		resp.SetBaseResponse(false, "Route planning header delete failed", "50005", nil)
		return
	}
	resp.SetBaseResponse(true, "Route planning headers deleted", "200", nil)
	return
}

func (s *TravelyService) DeleteRoutePlanningLinesByHeaderID(headerID uint64) error {
	var lines []models.RoutePlanningLines
	if err := s.DB.Table("route_planning_lines").
		Where("route_planning_header_id", headerID).
		Delete(&lines).Error; err != nil {
		return fmt.Errorf("error when find the route planning lines %w", err)
	}

	return nil
}
