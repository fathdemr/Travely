package middlewares

import (
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type Middlewares struct {
	DB          *gorm.DB
	Params      *viper.Viper
	MySecretKey string
}

func New(db *gorm.DB, params *viper.Viper) *Middlewares {
	return &Middlewares{
		DB:          db,
		Params:      params,
		MySecretKey: params.GetString("my_secret_key"),
	}
}
