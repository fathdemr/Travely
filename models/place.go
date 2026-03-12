package models

import (
	"fmt"
)

// Place bir rota üzerindeki gezilecek yeri temsil eder.
// Bu model, yerin adı, türü (müze, tarihi yer, park vb.), açıklaması,
// koordinatları ve giriş ücretini içerir. Rotaya eklenen tüm gezilecek
// yerler Place tablolarında saklanır ve tekrar kullanılabilir.
// swagger:model models.Place
type Place struct {
	ID            uint64    `json:"place_id,omitempty" gorm:"primary_key"`                                 // ID
	RouteID       uint64    `json:"route_id,omitempty" gorm:"primary_key"`                                 // Rotayı yapan ID
	Name          string    `json:"name" gorm:"type:varchar(100)"`                                         // İsmi
	PlaceType     PlaceType `json:"type" gorm:""`                                                          // Yer Tipi 1: Museum, 2:Park
	City          string    `json:"city" gorm:"type:varchar(100)"`                                         // Şehir
	PlaceTypeName string    `json:"type_name" gorm:"type:varchar(100)" example:"Museum, Park, Historical"` // Yer Tipi Adı
	Latitude      float32   `json:"latitude" gorm:"default:0"`                                             // Enlem
	Longitude     float32   `json:"longitude" gorm:"default:0"`                                            // Boylam
	EntryFee      float64   `json:"entry_fee" gorm:"default:0"`                                            // Giriş Ücreti
	BaseGuidRecordFields
}

type PlaceType uint32

const (
	PlaceTypeMuseum PlaceType = 1
	PlaceTypePark   PlaceType = 2
)

func (pt PlaceType) String() string {
	switch pt {
	case PlaceTypeMuseum:
		return "Müze"
	case PlaceTypePark:
		return "Park"
	default:
		return fmt.Sprintf("Bilinmeyen(%d)", pt)
	}
}
