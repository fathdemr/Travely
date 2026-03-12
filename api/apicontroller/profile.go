package apicontroller

import (
	"errors"
	"net/http"
	"travely/config"
	"travely/helper"
	"travely/models"
	"travely/services/CacheService"
	"travely/services/TravelyService"

	"github.com/gin-gonic/gin"
)

// PostProfileRegister
// @Summary Yeni Profil Oluştur
// @Description Yeni profil oluşturur.
// @Tags profile
// @Param profile body models.Profile  true "Profil Bilgileri gönderilir"
// @Accept json
// @Produce json
// @Success 200 {object} models.Profile
// @Failure 400 {string} string "[user is already registered], [invalid phone no]"
// @Router /exapi/profile/register [post]
func PostProfileRegister(c *gin.Context) {
	var form = models.Profile{}
	if err := c.BindJSON(&form); err != nil {
		helper.GinJSON(c, http.StatusBadRequest, err.Error(), form)
		return
	} else {
		var travelyService = TravelyService.New(config.DB, nil, config.Params)
		cacheService := CacheService.New(config.RedisClient)
		travelyService.UseCacheService(cacheService)
		if err := travelyService.Register(&form); err == nil {

			helper.GinJSON(c, http.StatusOK, form, "success")
			return
		} else {
			helper.GinJSON(c, http.StatusBadRequest, err.Error(), form)
			return
		}
	}
}

// POSTProfileLogin
// @Summary      Profile Login
// @Description  Profile Login
// @Tags         Profile
// @Accept       json
// @Produce      json
// @Param        request  body  Travely.LoginRequest  true  "Login Request"
// @Success      200  {object}  Travely.LoginResponse
// @Failure      400  {string}  "error,Invalid request"
// @Router       /exapi/profile/login [post]
func POSTProfileLogin(c *gin.Context) {
	var loginRequest TravelyService.LoginRequest
	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		helper.GinJSON(c, http.StatusBadRequest, "Invalid request", loginRequest)
		return
	}

	travelyService := TravelyService.New(config.DB, nil, config.Params)
	cacheService := CacheService.New(config.RedisClient)
	travelyService.UseCacheService(cacheService)
	loginResponse, err := travelyService.Login(loginRequest)
	if err != nil {
		if errors.Is(err, TravelyService.ErrTooManyAttempts) {
			helper.GinJSON(c, http.StatusTooManyRequests, err.Error(), loginRequest)
			return
		} else {
			helper.GinJSON(c, http.StatusBadRequest, err.Error(), loginRequest)
			return
		}
	}

	helper.GinJSON(c, http.StatusOK, loginResponse, loginRequest)
}
