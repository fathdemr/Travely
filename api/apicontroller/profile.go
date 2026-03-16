package apicontroller

import (
	"errors"
	"net/http"
	"travely/config"
	"travely/helper"
	"travely/models"
	"travely/services/CacheService"
	"travely/services/ExpiredTokenService"
	"travely/services/TravelyService"
	"travely/tokenhelper"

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
// @Param        request  body  TravelyService.LoginRequest  true  "Login Request"
// @Success      200  {object}  TravelyService.LoginResponse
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

// POSTProfileLogout
// @Summary Giris yapan kisinin oturumunu kapatir.
// @Description Giris yapan kisinin oturumunu kapatir.
// @Description Su islemler gerceklestirilir:
// @Description Token expired olarak kaydedilir ve bir daha ayni token'la request yapilamaz. Bu durumda kullanici tekrar oturum acmalidir.
// @Tags Profile
// @Accept  json
// @Produce  json
// @Security BearerAuth
// @Success 200  "No content"
// @Failure 400 {string} string "[player id is required]"
// @Failure 500 {string} string "[]"
// @Router /api/logout [post]
func POSTProfileLogout(c *gin.Context) {
	actor := tokenhelper.GetActor(c)
	tokenStr, _, err := tokenhelper.GetJWTTokenFromContextRsaFormat(c)
	if err != nil {
		helper.GinJSON(c, http.StatusBadRequest, err.Error(), nil)
		return
	}
	expiredTokenService := ExpiredTokenService.New(config.DB)
	exist, err := expiredTokenService.IsExistsByToken(tokenStr)
	if err != nil {
		helper.GinJSON(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	cacheService := CacheService.New(config.RedisClient)
	if !exist {
		var ExpiredToken models.ExpiredToken
		ExpiredToken.Token = tokenStr
		ExpiredToken.ContactID = actor.ID
		ExpiredToken.ExpiredTime = actor.ExpireDate

		ExpiredToken.SetCreatedUser(actor.ID, actor.FullName, actor.ClientIP)
		err = expiredTokenService.Create(&ExpiredToken)
		if err != nil {
			helper.GinJSON(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		cacheService.SetWithExpireDuration(ExpiredToken.Token, true, 7*24*60*60) // 7 gün cache'te tutuyoruz.
		c.Status(http.StatusOK)
		return
	}
	c.Status(http.StatusOK)
}
