package TravelyService

import (
	"context"
	"travely/models"
	"travely/services/CacheService"
	"travely/services/RelationalService"

	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type TravelyService struct {
	DB                *gorm.DB
	Params            *viper.Viper
	CacheService      *CacheService.CacheService
	Actor             *models.Profile
	RelationalService *RelationalService.RelationalService
}

func New(db *gorm.DB, actor *models.Profile, params *viper.Viper) (service *TravelyService) {
	service = &TravelyService{
		Actor:        actor,
		Params:       params,
		CacheService: nil,
	}

	service.DB = db.WithContext(service.GetServiceContext())
	service.RelationalService = RelationalService.New(service.DB)
	return service
}

func (s *TravelyService) UseCacheService(cacheService *CacheService.CacheService) {
	s.CacheService = cacheService
}

func (s *TravelyService) GetServiceContext() (ctx context.Context) {
	if s.Actor == nil {
		ctx = context.WithValue(context.Background(), "actor_id", "")
		ctx = context.WithValue(ctx, "actor_name", "System")
		return
	}

	if s.Actor.ID == "" {
		ctx = context.WithValue(context.Background(), "actor_id", "")
		ctx = context.WithValue(ctx, "actor_name", "System")
		return
	}

	ctx = context.WithValue(context.Background(), "actor_id", s.Actor.ID)
	ctx = context.WithValue(ctx, "actor_name", s.Actor.FullName)

	return
}
