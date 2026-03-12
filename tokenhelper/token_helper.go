package tokenhelper

import (
	"encoding/json"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ParseToken : Parse with token
func ParseToken(token *jwt.Token, ClaimsName string) interface{} {
	if token.Valid && token.Claims.(jwt.MapClaims)[ClaimsName] != nil {
		return token.Claims.(jwt.MapClaims)[ClaimsName]
	}
	return ""
}

func GetExpiredTimeFromToken(tokenString string) time.Time {
	token, _, err := new(jwt.Parser).ParseUnverified(tokenString, jwt.MapClaims{})
	if err != nil {
		log.Fatal(err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		log.Fatalf("Can't convert token's claims to standard claims")
	}

	var tm time.Time
	switch iat := claims["exp"].(type) {
	case float64:
		tm = time.Unix(int64(iat), 0)
	case json.Number:
		v, _ := iat.Int64()
		tm = time.Unix(v, 0)
	}
	return tm
}
