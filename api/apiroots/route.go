package apiroots

import (
	"travely/api/apicontroller"

	"github.com/gin-gonic/gin"
)

func RouteRoot(api *gin.RouterGroup) {
	api.POST("/route", apicontroller.POSTCreateRoute)
}
