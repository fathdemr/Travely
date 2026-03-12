package RelationalService

import (
	"travely/models"

	"gorm.io/gorm"
)

// RelationalService : Veri tabanı ile ilişkisel işlemleri gerçekleştiren hizmet türüdür.
type RelationalService struct {
	DB *gorm.DB
}

// New : Yeni bir RelationalService örneği oluşturur ve verilen gorm.DB yapısını kullanır.
func New(db *gorm.DB) *RelationalService {
	return &RelationalService{DB: db}
}

// RelationNames : İlişkisel veri türlerini tanımlamak için kullanılan bir enumerasyon türüdür.
type RelationNames int

const (
	Route RelationNames = iota
)

// String : RelationNames türündeki bir değerin string karşılığını döner.
func (r RelationNames) String() string {
	return [...]string{"Route"}[r]
}

// RelationTables : İlişkisel tablo türlerini temsil eden bir veri tipidir.
type RelationTables int

// Route : RelationTables ile ilgili Route değerini temsil eder.
const (
	Place RelationTables = iota
	Transport
)

// String : RelationTables türünde bir değeri temsil eden string değeri döner.
func (b RelationTables) String() string {
	return [...]string{"Place", "Transport"}[b]
}

// Update : Belirtilen ilişkisel veriyi güncellemek için kullanılır. Eski kayıtları silip yeni verilen listeyi ekler.
func (s *RelationalService) Update(Relation RelationNames, RelationID uint64, TableID RelationTables, list []models.BaseListS) error {

	return s.DB.Transaction(func(tx *gorm.DB) error {
		// eski kayıtları sil
		if err := tx.Exec(
			"delete from relationals where relation_name = ? and relation_id = ? and related_name = ?",
			Relation.String(), RelationID, TableID.String(),
		).Error; err != nil {
			return err
		}

		var relationals []models.Relational
		for _, v := range list {
			relationals = append(relationals, models.Relational{
				RelationName: Relation.String(),
				RelationID:   RelationID,
				RelatedName:  TableID.String(),
				RelatedID:    v.Key,
			})
		}
		return tx.Create(&relationals).Error
	})
}

// UpdateRouteTransport : Route için Transport'ları günceller.
func (s *RelationalService) UpdateRouteTransport(id uint64, list []models.BaseListS) error {
	return s.Update(Route, id, Transport, list)
}

// UpdateRoutePlace : Route için Place'leri günceller.
func (s *RelationalService) UpdateRoutePlace(id uint64, list []models.BaseListS) error {
	return s.Update(Route, id, Place, list)
}

// List : Belirtilen ilişki adı, ilişki ID'si ve tablo ID'sine göre ilişkili kayıtlar listesini döner.
func (s *RelationalService) List(Relation RelationNames, RelationID uint64, TableID RelationTables) (list []models.BaseListS) {
	switch TableID {
	case Place:
		s.DB.
			Table("relationals").
			Select("distinct related_id as \"key\", places.name as value").
			Joins("left join places on places.place_id = related_id").
			Where("relation_name = ? and relation_id = ? and related_name = ?",
				Relation.String(), RelationID, TableID.String()).
			Scan(&list)
		return list
	case Transport:
		s.DB.
			Table("relationals").
			Select("distinct related_id as \"key\", transports.name as value").
			Joins("left join transports on transports.id = related_id").
			Where("relation_name = ? and relation_id = ? and related_name = ?",
				Relation.String(), RelationID, TableID.String()).
			Scan(&list)
		return list
	default:
		return nil
	}
}

// GetRouteTransport : Route için Transport'ları getirir
func (s *RelationalService) GetRouteTransport(id uint64) []models.BaseListS {
	return s.List(Route, id, Transport)
}

// GetRoutePlace : Route için Place'leri getirir
func (s *RelationalService) GetRoutePlace(id uint64) []models.BaseListS {
	return s.List(Route, id, Place)
}
