package models

import (
	"time"
)

type ActivityCategory string

const (
	CategoryMuseum     ActivityCategory = "museum"
	CategoryTheatre    ActivityCategory = "theatre"
	CategoryConcert    ActivityCategory = "concert"
	CategoryChurch     ActivityCategory = "church"
	CategoryRestaurant ActivityCategory = "restaurant"
	CategoryTour       ActivityCategory = "tour"
	CategoryOutdoor    ActivityCategory = "outdoor"
	CategoryShopping   ActivityCategory = "shopping"
	CategoryNightlife  ActivityCategory = "nightlife"
	CategoryOther      ActivityCategory = "other"
)

func (c ActivityCategory) Label() string {
	labels := map[ActivityCategory]string{
		CategoryMuseum:     "Müze",
		CategoryTheatre:    "Tiyatro",
		CategoryConcert:    "Konser",
		CategoryChurch:     "Kilise",
		CategoryRestaurant: "Restoran",
		CategoryTour:       "Tur",
		CategoryOutdoor:    "Outdoor",
		CategoryShopping:   "Alışveriş",
		CategoryNightlife:  "Gece Hayatı",
		CategoryOther:      "Diğer",
	}
	if l, ok := labels[c]; ok {
		return l
	}
	return string(c)
}

type Activity struct {
	ID                  uint64           `json:"id"      gorm:"primaryKey"`
	RoutePlanningLineID uint64           `json:"stop_id"`
	Title               string           `json:"title"   gorm:"type:varchar(200);not null"`
	Description         string           `json:"description,omitempty"`
	Category            ActivityCategory `json:"category" gorm:"type:varchar(20);default:'other'"`
	StartsAt            time.Time        `json:"starts_at,omitempty"`
	DurationMin         int16            `json:"duration_min,omitempty"`
	PriceAmount         int              `json:"price_amount,omitempty"`
	PriceCurrency       string           `json:"price_currency,omitempty" gorm:"type:char(3)"`
	BookingURL          string           `json:"booking_url,omitempty"`
	ExternalID          string           `json:"external_id,omitempty" gorm:"type:varchar(255)"`
	Notes               string           `json:"notes,omitempty"`
	BaseGuidRecordFields
}

/*
"stays":{
            "accommodation_type":"hotel",
            "property_name": "Avenue Hotel",
            "check_in_at": "2026-04-03T22:00:00Z",
            "check_out_at": "2026-04-03T10:00:00Z",
            "confirmation_code": "",
            "price_per_night_amount": "25",
            "price_total_amount": "25",
            "price_currency": "$",
            "booking_url": "http://booking.com",
            "notes": ""
        }
*/
