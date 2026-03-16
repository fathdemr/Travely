package models

import "time"

type RoutePlanningLines struct {
	ID                    uint64     `json:"id" gorm:"primary_key"` // stop id
	RoutePlanningHeaderID uint64     `json:"route_planning_header_id"`
	Position              int16      `json:"position"    gorm:"not null"`
	ArrivalDate           time.Time  `json:"arrival_date,omitempty"   gorm:"type:date"`
	DepartureDate         time.Time  `json:"departure_date,omitempty" gorm:"type:date"`
	Notes                 string     `json:"notes,omitempty"`
	Stays                 []Stay     `json:"stays,omitempty" gorm:"-"`
	Activities            []Activity `json:"activities,omitempty" gorm:"-"`
	BaseGuidRecordFields
}
