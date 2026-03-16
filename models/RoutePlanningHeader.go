package models

import "time"

// RoutePlanningHeader bir kullanıcının oluşturduğu gezi rotasını temsil eder.
// Bu rota, seçilen gezilecek yerler (Places) ve ulaşım araçları (Transports) ile
// bir başlangıç ve bitiş noktası arasında planlanmış gezi akışını içerir.
// Rotalar kullanıcıya özeldir ve birden fazla yer ile ulaşım aracını ilişkilendirebilir.
// swagger:model models.Route
type RoutePlanningHeader struct {
	ID                 uint64               `json:"id,omitempty" gorm:"primaryKey"`                       // ID
	ProfileID          string               `json:"profile_id" gorm:"type:varchar(36)"`                   // Rotayı Yapan Kullanıcı ID
	Title              string               `json:"title" gorm:"type:varchar(100)"`                       // Rota Başlığı
	Visibility         Visibility           `json:"visibility" gorm:"type:varchar(20);default:'private'"` // Rota Görünürlüğü
	IsTemplate         bool                 `json:"is_template" gorm:"type:bool;default:false"`           // Template mi?
	ForkedFromID       uint64               `json:"forked_from_id" gorm:"type:bigint;default:0"`          // Fork Edilen Rota id'si
	TemplateSourceID   uint64               `json:"template_source_id" gorm:"type:bigint;default:0"`      //
	Description        string               `json:"description" gorm:"type:varchar(255)"`                 // Rota Açıklaması
	ForkCount          int                  `json:"fork_count"         gorm:"default:0"`                  // Fork Sayısı
	SaveCount          int                  `json:"save_count"         gorm:"default:0"`                  // Kaydetme Sayısı
	ViewCount          int                  `json:"view_count"         gorm:"default:0"`                  // Görüntülenme Sayısı
	StartDate          time.Time            `json:"start_date" gorm:"type:date;not null"`                 // Başlangıç Zamanı
	EndDate            time.Time            `json:"end_date" gorm:"type:date;not null"`                   // Bitiş Zamanı
	RoutePlanningLines []RoutePlanningLines `json:"route_planing_lines" gorm:"-"`
	BaseGuidRecordFields
}

type Visibility string

const (
	VisibilityPrivate  Visibility = "private"
	VisibilityUnlisted Visibility = "unlisted"
	VisibilityPublic   Visibility = "public"
)
