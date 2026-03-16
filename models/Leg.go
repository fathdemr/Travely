package models

import (
	"time"
)

type TransportType string

const (
	TransportFlight TransportType = "flight"
	TransportBus    TransportType = "bus"
	TransportTrain  TransportType = "train"
	TransportFerry  TransportType = "ferry"
	TransportCar    TransportType = "car"
	TransportTaxi   TransportType = "taxi"
	TransportOther  TransportType = "other"
)

type Leg struct {
	ID            uint64        `json:"id"             gorm:"primaryKey"`
	RouteID       uint64        `json:"route_id"`
	FromStopID    uint64        `json:"from_stop_id"`
	ToStopID      uint64        `json:"to_stop_id"`
	TransportType TransportType `json:"transport_type" gorm:"type:varchar(20);not null"`
	Carrier       string        `json:"carrier,omitempty"    gorm:"type:varchar(100)"`
	TicketRef     string        `json:"ticket_ref,omitempty" gorm:"type:varchar(100)"`
	DepartsAt     time.Time     `json:"departs_at,omitempty"`
	ArrivesAt     time.Time     `json:"arrives_at,omitempty"`

	// Para: kuruş/cent cinsinden. 8990 + "EUR" = €89.90
	PriceAmount   *int    `json:"price_amount,omitempty"`
	PriceCurrency *string `json:"price_currency,omitempty" gorm:"type:char(3)"`

	Notes     *string   `json:"notes,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// İlişkiler
	Segments []LegSegment `json:"segments,omitempty" gorm:"foreignKey:LegID;constraint:OnDelete:CASCADE"`
}

// PriceFloat → UI gösterimi için float dönüşümü
func (l *Leg) PriceFloat() *float64 {
	if l.PriceAmount == nil {
		return nil
	}
	f := float64(*l.PriceAmount) / 100
	return &f
}

type LegSegment struct {
	ID             uint64        `json:"id"      gorm:"primaryKey"`
	LegID          uint64        `json:"leg_id"`
	Position       int16         `json:"position" gorm:"not null"`
	FromLocationID uint64        `json:"from_location_id"`
	ToLocationID   uint64        `json:"to_location_id"`
	TransportType  TransportType `json:"transport_type"   gorm:"type:varchar(20);not null"`
	Carrier        string        `json:"carrier,omitempty"       gorm:"type:varchar(100)"`
	FlightNumber   string        `json:"flight_number,omitempty" gorm:"type:varchar(20)"`
	DepartsAt      time.Time     `json:"departs_at,omitempty"`
	ArrivesAt      time.Time     `json:"arrives_at,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
}
