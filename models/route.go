package models

// Route bir kullanıcının oluşturduğu gezi rotasını temsil eder.
// Bu rota, seçilen gezilecek yerler (Places) ve ulaşım araçları (Transports) ile
// bir başlangıç ve bitiş noktası arasında planlanmış gezi akışını içerir.
// Rotalar kullanıcıya özeldir ve birden fazla yer ile ulaşım aracını ilişkilendirebilir.
// swagger:model models.Route
type Route struct {
	ID         uint64      `json:"id,omitempty" gorm:"primaryKey"`     // ID
	ProfileID  string      `json:"profile_id" gorm:"type:varchar(36)"` // Rotayı Yapan Kullanıcı ID
	Name       string      `json:"name" gorm:"type:varchar(100)"`      // Rota Adı
	Places     []Place     `json:"places,omitempty" gorm:"-"`          // Rotada Gezilecek Yerler
	Transports []Transport `json:"transports,omitempty" gorm:"-"`      // Rotada Kullanılacak Ulaşımlar
	BaseGuidRecordFields
}
