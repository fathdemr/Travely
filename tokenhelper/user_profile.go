package tokenhelper

import (
	"errors"
	"strings"
	"travely/config"
	"travely/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func GetJWTTokenFromContext(c *gin.Context) (string, *jwt.Token, error) {
	tokenStr := c.Request.Header.Get("Authorization")
	tokenStr = strings.Replace(tokenStr, "Bearer ", "", 10)
	tokenStr = strings.Replace(tokenStr, "bearer ", "", 10)
	if tokenStr == "" {
		return "", nil, nil
	}
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
		return []byte(config.Params.GetString("crypto.my_secret_key")), nil
	})
	return tokenStr, token, err
}

func GetJWTTokenFromContextRsaFormat(c *gin.Context) (string, *jwt.Token, error) {
	tokenStr := c.Request.Header.Get("Authorization")
	tokenStr = strings.Replace(tokenStr, "Bearer ", "", 10)
	tokenStr = strings.Replace(tokenStr, "bearer ", "", 10)
	if tokenStr == "" {
		return "", nil, nil
	}

	publicKey, err := jwt.ParseRSAPublicKeyFromPEM([]byte(config.Params.GetString("crypto.rsa_public_key")))
	if err != nil {
		return "", nil, nil
	}

	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
		return publicKey, nil
	})
	return tokenStr, token, err
}

func GetActor(c *gin.Context) *models.Profile {
	var actor models.Profile
	if m, isExist := c.Get("actor"); isExist {
		actor = m.(models.Profile)
		actor.ClientIP = c.ClientIP()
	}
	return &actor
}

func GetUserFromContext(c *gin.Context) (string, string, error) {
	_, jwtToken, err := GetJWTTokenFromContext(c)
	if err != nil {
		return "", "", err
	}
	if !jwtToken.Valid {
		return "", "", errors.New("invalid token")
	}
	userID, ok := ParseToken(jwtToken, "id").(string)
	if userID == "" || !ok {
		return "", "", errors.New("invalid user id")
	}

	var name string
	name, ok = ParseToken(jwtToken, "Name").(string)
	if name == "" || !ok {
		return "", "", errors.New("invalid user name")
	}

	return userID, name, nil
}
