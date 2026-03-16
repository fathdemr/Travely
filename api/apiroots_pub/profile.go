package apiroots_pub

import (
	"travely/api/apicontroller"

	"github.com/gin-gonic/gin"
)

// ProfileRoot : is a function that related to Profile logics.
func ProfileRoot(pubAPI *gin.RouterGroup) {
	pubAPI.POST("/profile/register", apicontroller.PostProfileRegister)
	pubAPI.POST("/profile/login", apicontroller.POSTProfileLogin)
	pubAPI.POST("/profile/logout", apicontroller.POSTProfileLogout)
}
