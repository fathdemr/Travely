package models

import (
	"time"
)

type AccommodationType string

const (
	AccommodationHotel   AccommodationType = "hotel"
	AccommodationHostel  AccommodationType = "hostel"
	AccommodationAirbnb  AccommodationType = "airbnb"
	AccommodationCamping AccommodationType = "camping"
	AccommodationFriend  AccommodationType = "friend"
	AccommodationOther   AccommodationType = "other"
)

type Stay struct {
	ID                  uint64            `json:"id"      gorm:"primaryKey"`
	RoutePlanningLineID uint64            `json:"stop_id"`
	AccommodationType   AccommodationType `json:"accommodation_type" gorm:"type:varchar(20);default:'hotel'"`
	PropertyName        string            `json:"property_name,omitempty" gorm:"type:varchar(200)"`
	CheckInAt           time.Time         `json:"check_in_at,omitempty"`
	CheckOutAt          time.Time         `json:"check_out_at,omitempty"`
	ConfirmationCode    string            `json:"confirmation_code,omitempty" gorm:"type:varchar(100)"`
	PricePerNightAmount int               `json:"price_per_night_amount,omitempty"`
	PriceTotalAmount    int               `json:"price_total_amount,omitempty"`
	PriceCurrency       string            `json:"price_currency,omitempty" gorm:"type:char(3)"`
	BookingURL          string            `json:"booking_url,omitempty"`
	Notes               string            `json:"notes,omitempty"`
	BaseGuidRecordFields
}
