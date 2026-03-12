package apicontroller

import (
	"net/http"
	"travely/config"
	"travely/helper"
	"travely/models"
	"travely/services/CacheService"
	"travely/services/TravelyService"
	"travely/tokenhelper"

	"github.com/gin-gonic/gin"
)

// POSTCreateRoute
// @Summary      Rota oluşturur
// @Description  Rota oluşturur
// @Tags         Route
// @Accept       json
// @Produce      json
// @Param        request  body  models.Route  true  "Login Request"
// @Success      200  {object}  models.BaseServiceResponse{data=models.Route}
// @Failure 400 {object} B1SharedModels.BaseServiceResponse "Geçersiz istek"
// @Failure 500 {object} B1SharedModels.BaseServiceResponse "Sunucu hatası"
// @Router       /api/route/ [post]
func POSTCreateRoute(c *gin.Context) {
	var resp models.BaseServiceResponse
	var form models.Route
	actor := tokenhelper.GetActor(c)
	if err := c.BindJSON(&form); err != nil {
		resp.SetBaseResponse(false, "Invalid request: "+err.Error(), "400", nil)
		helper.GinJSON(c, http.StatusBadRequest, resp, form)
		return
	}
	travelyService := TravelyService.New(config.DB, actor, config.Params)
	cacheService := CacheService.New(config.RedisClient)
	travelyService.UseCacheService(cacheService)
	resp = travelyService.CreateRoute(&form)
	if !resp.Success {
		helper.GinJSON(c, http.StatusInternalServerError, resp, form)
		return
	}
	helper.GinJSON(c, http.StatusOK, resp, form)
}
