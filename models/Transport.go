package models

import (
	"fmt"
)

// Transport bir rota üzerindeki ulaşım aracını veya hattını temsil eder.
// Bu model, aracın türü (metro, otobüs, taksi vb.), kalkış ve varış saatleri,
// fiyat bilgisi ve hangi yerler arasında çalıştığını içerir.
// Rotanın zaman çizelgesi ve maliyet hesaplamasında kullanılır.
// swagger:model models.Transport
type Transport struct {
	ID      uint64 `json:"transport_id,omitempty" gorm:"primary_key"` // ID
	RouteID uint64 `json:"route_id,omitempty" gorm:"primary_key"`     // Rotayı yapan ID
	// TODO bu kısmı düşün id mi olmalı?
	FromPlaceID   string        `json:"from_place_id" gorm:"type:varchar(36)"`                                   // Başlangıç Yer ID
	ToPlaceID     string        `json:"to_place_id" gorm:"type:varchar(36)"`                                     // Bitiş Yer ID
	Name          string        `json:"name" gorm:"type:varchar(100)"`                                           // İsmi
	TransportType TransportType `json:"transport_type" gorm:"" `                                                 // Ulaşım Tipi 1: Metro, 2: Bus, 3: Taxi
	TransportName string        `json:"transport_type_name" gorm:"type:varchar(100)" example:"Metro, Bus, Taxi"` // Ulaşım Tipi Adı
	Departure     string        `json:"departure" gorm:"type:varchar(100)" example:""`                           // Kalkış Zamanı
	Arrival       string        `json:"arrival" gorm:"type:varchar(100)" example:""`                             // İniş Zamanı
	Price         float64       `json:"price" gorm:"default:0"`                                                  // Ulaşım Fiyatı
	BaseGuidRecordFields
}

// TransportType ulaşım tiplerini belirtmek için kullanılan enum
type TransportType uint32

const (
	TransportTypeBus    TransportType = 1 // Otobüs
	TransportTypeTaxi   TransportType = 2 // Taksi
	TransportTypeFlight TransportType = 3 // Uçak
)

func (t TransportType) String() string {
	switch t {
	case TransportTypeBus:
		return "Otobüs"
	case TransportTypeTaxi:
		return "Taksi"
	case TransportTypeFlight:
		return "Uçak"
	default:
		return fmt.Sprintf("Bilinmeyen(%d)", t)
	}
}
