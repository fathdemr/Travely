package models

type Relational struct {
	RelationName string `json:"relation_name,omitempty" gorm:"primary_key"`                                  // İlişki Türü. Örneğin, Kampanya(Campaign),Haber (News), Hizmet(Service), Ürün (Item) Gibi
	RelationID   uint64 `json:"relation_id,omitempty" gorm:"primary_key"`                                    // İlgili Kayıt ID
	RelatedName  string `json:"related_name" gorm:"primary_key;index:IX_relationals_related_namereleted_id"` // İlgili Kaydın Adı city,segment,station
	RelatedID    string `json:"related_id" gorm:"primary_key"`                                               // İlgili Kaydın ID'si
}
