package helper

import "github.com/gin-gonic/gin"

func GinJSON(c *gin.Context, // context
	status int, // http status
	response, // response
	request any, // request
) {
	c.Set("x-log-response-body", response)
	c.Set("x-log-request-body", request)
	c.Set("x-log-enable", true)
	c.JSON(status, response)
}
