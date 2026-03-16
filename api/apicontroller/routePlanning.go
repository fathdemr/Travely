package apicontroller

import (
	"net/http"
	"strconv"
	"travely/config"
	"travely/helper"
	"travely/models"
	"travely/services/CacheService"
	"travely/services/TravelyService"
	"travely/tokenhelper"

	"github.com/gin-gonic/gin"
)

// POSTRoutePlanning
// @Summary      Rota oluşturur
// @Description  Rota oluşturur
// @Tags         RoutePlanning
// @Accept       json
// @Produce      json
// @Param        request  body  models.RoutePlanningHeader  true  "Rota Request"
// @Success      200  {object}  models.BaseServiceResponse{data=models.RoutePlanningHeader}
// @Failure 400 {object} models.BaseServiceResponse "Geçersiz istek"
// @Failure 500 {object} models.BaseServiceResponse "Sunucu hatası"
// @Router       /api/route_planning [post]
func POSTRoutePlanning(c *gin.Context) {
	var resp models.BaseServiceResponse
	var form models.RoutePlanningHeader
	actor := tokenhelper.GetActor(c)
	if err := c.BindJSON(&form); err != nil {
		resp.SetBaseResponse(false, "Invalid request: "+err.Error(), "400", nil)
		helper.GinJSON(c, http.StatusBadRequest, resp, form)
		return
	}
	travelyService := TravelyService.New(config.DB, actor, config.Params)
	cacheService := CacheService.New(config.RedisClient)
	travelyService.UseCacheService(cacheService)
	resp = travelyService.CreateRoutePlanning(form)
	if !resp.Success {
		helper.GinJSON(c, http.StatusInternalServerError, resp, form)
		return
	}
	helper.GinJSON(c, http.StatusOK, resp, form)
}

// PUTRoutePlanning
// @Summary Rota planlamasını günceller
// @Description Bu endpoint, mevcut rota planlaması üzerinde güncelleme yapılmasını sağlar
// @Tags RoutePlanning
// @Accept json
// @Produce json
// @Param form body models.RoutePlanningHeader true "Rota Planlama Verileri"
// @Success 200 {object} models.BaseServiceResponse{data=models.RoutePlanningHeader}
// @Failure 400 {object} models.BaseServiceResponse
// @Router /api/route_planning [put]
func PUTRoutePlanning(c *gin.Context) {
	var resp models.BaseServiceResponse
	var form models.RoutePlanningHeader
	actor := tokenhelper.GetActor(c)
	if err := c.ShouldBindJSON(&form); err != nil {
		resp.SetBaseResponse(false, "Invalid request: "+err.Error(), "400", nil)
		helper.GinJSON(c, http.StatusBadRequest, resp, form)
		return
	}
	travelyService := TravelyService.New(config.DB, actor, config.Params)
	cacheService := CacheService.New(config.RedisClient)
	travelyService.UseCacheService(cacheService)
	resp = travelyService.UpdateRoutePlanning(form)
	if !resp.Success {
		resp.SetBaseResponse(false, resp.Message, "400", form)
		helper.GinJSON(c, http.StatusInternalServerError, resp, form)
		return
	}
	helper.GinJSON(c, http.StatusOK, resp, form)
}

// DELETERoutePlanningByID
// @Summary Rota planlamasını ID ile siler
// @Description Bu endpoint, belirtilen ID'ye göre bir rota planlamasını silmek için kullanılır
// @Tags RoutePlanning
// @Accept json
// @Produce json
// @Param id path int true "Route Planning ID"
// @Success 200 {object} models.BaseServiceResponse
// @Failure 400 {object} models.BaseServiceResponse
// @Router /api/route_planning/{id} [delete]
func DELETERoutePlanningByID(c *gin.Context) {
	var resp models.BaseServiceResponse
	actor := tokenhelper.GetActor(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		resp.SetBaseResponse(false, "Route Planning ID is required", "400", nil)
		helper.GinJSON(c, http.StatusBadRequest, resp, id)
		return
	}
	travelyService := TravelyService.New(config.DB, actor, config.Params)
	cacheService := CacheService.New(config.RedisClient)
	travelyService.UseCacheService(cacheService)
	resp = travelyService.DeleteRoutePlanningHeaderByID(id)
	if !resp.Success {
		resp.SetBaseResponse(false, resp.Message, "50001", id)
		helper.GinJSON(c, http.StatusInternalServerError, resp, id)
		return
	}
	helper.GinJSON(c, http.StatusOK, resp, id)
}

// GETRoutePlanningByID
// @Summary Belirtilen ID'ye sahip rota planlama bilgisini getirir
// @Description Bu endpoint, belirtilen ID ile ilgili rota planlama verilerini döner
// @Tags RoutePlanning
// @Accept json
// @Produce json
// @Param id path int true "Route Planning ID"
// @Success 200 {object} models.BaseServiceResponse{data=models.RoutePlanningHeader}
// @Failure 400 {object} models.BaseServiceResponse
// @Router /api/route_planning/{id} [get]
func GETRoutePlanningByID(c *gin.Context) {
	var resp models.BaseServiceResponse
	actor := tokenhelper.GetActor(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		resp.SetBaseResponse(false, "Route Planning ID is required", "400", nil)
		helper.GinJSON(c, http.StatusBadRequest, resp, id)
		return
	}
	travelyService := TravelyService.New(config.DB, actor, config.Params)
	cacheService := CacheService.New(config.RedisClient)
	travelyService.UseCacheService(cacheService)
	resp = travelyService.GetRoutePlanningHeaderByID(id)
	if !resp.Success {
		resp.SetBaseResponse(false, resp.Message, "5001", nil)
		helper.GinJSON(c, http.StatusInternalServerError, resp, id)
		return
	}
	helper.GinJSON(c, http.StatusOK, resp, id)
}

// GETMyRoutePlannings
// @Summary Kullanıcıya ait rota planlarını getirir
// @Description Bu endpoint, giriş yapan kullanıcı için kayıtlı olan rota planlarını HTTP GET isteğiyle döner
// @Tags RoutePlanning
// @Accept json
// @Produce json
// @Success 200 {object} models.BaseServiceResponse{data=[]models.RoutePlanningHeader}
// @Failure 500 {object} models.BaseServiceResponse
// @Router /api/my_route_plannings [get]
func GETMyRoutePlannings(c *gin.Context) {
	actor := tokenhelper.GetActor(c)
	travelyService := TravelyService.New(config.DB, actor, config.Params)
	cacheService := CacheService.New(config.RedisClient)
	travelyService.UseCacheService(cacheService)
	resp := travelyService.GetMyRoutePlanningListByProfileID()
	if !resp.Success {
		resp.SetBaseResponse(false, "Get route planning list failed", "50001", nil)
		helper.GinJSON(c, http.StatusInternalServerError, resp, nil)
		return
	}
	helper.GinJSON(c, http.StatusOK, resp, nil)
}
