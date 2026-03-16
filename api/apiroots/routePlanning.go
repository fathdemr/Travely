package apiroots

import (
	"travely/api/apicontroller"

	"github.com/gin-gonic/gin"
)

func RouteRoot(api *gin.RouterGroup) {
	api.POST("/route_planning", apicontroller.POSTRoutePlanning)
	api.PUT("/route_planning", apicontroller.PUTRoutePlanning)
	api.DELETE("/route_planning/:id", apicontroller.DELETERoutePlanningByID)
	api.GET("/route_planning/:id", apicontroller.GETRoutePlanningByID)
	api.GET("/my_route_plannings/", apicontroller.GETMyRoutePlannings)
}
