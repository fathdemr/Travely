package ExpiredTokenService

import (
	"travely/models"

	"gorm.io/gorm"
)

type ExpiredTokenService struct {
	db *gorm.DB
}

func New(db *gorm.DB) *ExpiredTokenService {
	return &ExpiredTokenService{
		db: db,
	}
}

func (s *ExpiredTokenService) Create(t *models.ExpiredToken) error {
	return s.db.Create(t).Error
}

func (s *ExpiredTokenService) CreateBulk(tokens []models.ExpiredToken) error {
	return s.db.Create(tokens).Error
}

func (s *ExpiredTokenService) DeleteByID(id uint64) (err error) {
	err = s.db.Where("id = ?", id).Delete(&models.ExpiredToken{}).Error
	return
}

func (s *ExpiredTokenService) DeleteByQuery(query string, values ...any) (err error) {
	err = s.db.Where(query, values...).Delete(&models.ExpiredToken{}).Error
	return
}

func (s *ExpiredTokenService) GetByID(id uint64) (res models.ExpiredToken, err error) {
	err = s.db.Table("expired_tokens").Find(&res, id).Error
	return
}

func (s *ExpiredTokenService) GetByQuery(query string, values ...any) (res []models.ExpiredToken, err error) {
	err = s.db.Table("expired_tokens").Where(query, values...).Find(&res).Error
	return
}

func (s *ExpiredTokenService) GetCountByQuery(query string, values ...any) (int64, error) {
	var count int64
	err := s.db.Model(&models.ExpiredToken{}).
		Where(query, values...).
		Count(&count).
		Error
	return count, err
}

func (s *ExpiredTokenService) IsExistsByToken(token string) (bool, error) {
	var count int64
	err := s.db.Table("expired_tokens").
		Where("token = ?", token).Count(&count).Error
	return count > 0, err
}

func (s *ExpiredTokenService) IsExistsByID(id uint64) (bool, error) {
	var count int64
	err := s.db.Model(&models.ExpiredToken{}).
		Where("id = ?", id).Count(&count).Error
	return count > 0, err
}
func (s *ExpiredTokenService) IsExistsByQuery(query string, values ...any) (bool, error) {
	var count int64
	err := s.db.Model(&models.ExpiredToken{}).
		Where(query, values...).Count(&count).Error
	return count > 0, err
}

func (s *ExpiredTokenService) Update(t *models.ExpiredToken) error {
	return s.db.Save(t).Error
}
