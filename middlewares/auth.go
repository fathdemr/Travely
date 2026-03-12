package middlewares

import (
	"crypto/rsa"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
	"travely/models"
	"travely/tokenhelper"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var errUnauthorized = "Unauthorized"

// publicKey cache to avoid reading file on every request
var (
	publicKeyCache     *rsa.PublicKey
	publicKeyCacheLock sync.RWMutex
)

// loadPublicKey loads and caches the RSA public key
func (m *Middlewares) loadPublicKey() (*rsa.PublicKey, error) {
	publicKeyCacheLock.RLock()
	if publicKeyCache != nil {
		publicKeyCacheLock.RUnlock()
		return publicKeyCache, nil
	}
	publicKeyCacheLock.RUnlock()

	publicKeyCacheLock.Lock()
	defer publicKeyCacheLock.Unlock()

	// Double-check after acquiring write lock
	if publicKeyCache != nil {
		return publicKeyCache, nil
	}

	publicKeyStr := m.Params.GetString("crypto.rsa_public_key")
	if publicKeyStr == "" {
		return nil, fmt.Errorf("crypto.rsa_public_key parametresi tanımlı değil")
	}

	publicKey, err := jwt.ParseRSAPublicKeyFromPEM([]byte(publicKeyStr))
	if err != nil {
		return nil, fmt.Errorf("public key parse edilemedi: %w", err)
	}

	publicKeyCache = publicKey
	return publicKey, nil
}

// CheckToken : Token kontrolü yapar. Middleware olarak kullanılır.
// RS256 algoritması ile imzalanmış tokenları doğrular (asymmetric key verification)
func (m *Middlewares) CheckToken(c *gin.Context) {
	c.Header("Access-Control-Allow-Origin", "*")
	if c.Request.Method == "OPTIONS" {
		if len(c.Request.Header["Access-Control-Request-Headers"]) > 0 {
			c.Header("Access-Control-Allow-Headers", c.Request.Header["Access-Control-Request-Headers"][0])
		}
	}
	var tokenStr = c.Request.Header.Get("Authorization")
	tokenStr = strings.Replace(tokenStr, "Bearer ", "", 1)
	tokenStr = strings.Replace(tokenStr, "bearer ", "", 1)

	// Load RSA public key
	publicKey, err := m.loadPublicKey()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Public key yüklenemedi: %v", err)})
		c.Abort()
		return
	}

	// Parse and verify token with RS256
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		// Verify signing algorithm - only accept RS256
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("not RSA signing method")
		}
		return publicKey, nil
	})
	if err == nil && token.Valid {
		// Validate iat (issued at) and nbf (not before) claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, "Invalid token claims")
			c.Abort()
			return
		}

		now := time.Now().Unix()
		clockSkewSeconds := int64(m.Params.GetInt64("crypto.clock_skew_seconds"))
		if clockSkewSeconds == 0 {
			clockSkewSeconds = 300 // Default 5 minutes tolerance
		}

		// Check iat (issued at) - token gelecekte oluşturulmuş olmamalı
		if iat, exists := claims["iat"].(float64); exists {
			if int64(iat) > now+clockSkewSeconds {
				c.JSON(http.StatusUnauthorized, "Token issued in the future - invalid iat claim")
				c.Abort()
				return
			}
		}

		// Check nbf (not before) - token henüz kullanıma hazır olmayabilir
		if nbf, exists := claims["nbf"].(float64); exists {
			if int64(nbf) > now+clockSkewSeconds {
				c.JSON(http.StatusUnauthorized, "Token not yet valid - nbf claim not satisfied")
				c.Abort()
				return
			}
		}

		var exists bool
		dbErr := m.DB.
			Raw(`SELECT EXISTS (SELECT 1 FROM expired_tokens WHERE token = ?)`, tokenStr).Scan(&exists).Error
		if dbErr != nil {
			c.JSON(http.StatusInternalServerError, dbErr.Error())
			c.Abort()
			return
		}
		if exists {
			c.JSON(http.StatusUnauthorized, "Invalid token. Please sign-in again")
			c.Abort()
			return
		}

		userID := tokenhelper.ParseToken(token, "id").(string)
		c.Set("user_id", userID)
		userName := tokenhelper.ParseToken(token, "Name").(string)
		exp := tokenhelper.ParseToken(token, "exp").(float64)
		c.Set("user_name", userName)

		actor := models.Profile{
			ID:         userID,
			FullName:   userName,
			ExpireDate: time.Unix(int64(exp), 0),
			ClientIP:   c.ClientIP(),
		}

		c.Set("actor", actor)
		c.Set("exp", time.Unix(int64(exp), 0))
		c.Next()

		return
	}
	c.JSON(http.StatusUnauthorized, fmt.Sprintf("%s for %s", errUnauthorized, err.Error()))
	c.Abort()
}

func (m *Middlewares) CheckTokenWithoutAbort(c *gin.Context) {
	c.Header("Access-Control-Allow-Origin", "*")
	if c.Request.Method == "OPTIONS" {
		if len(c.Request.Header["Access-Control-Request-Headers"]) > 0 {
			c.Header("Access-Control-Allow-Headers", c.Request.Header["Access-Control-Request-Headers"][0])
		}
	}
	var tokenStr = c.Request.Header.Get("Authorization")
	tokenStr = strings.Replace(tokenStr, "Bearer ", "", 1)
	tokenStr = strings.Replace(tokenStr, "bearer ", "", 1)

	// Load RSA public key
	publicKey, err := m.loadPublicKey()
	if err != nil {
		// Just continue without aborting
		c.Next()
		return
	}

	// Parse and verify token with RS256
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		// Verify signing algorithm - only accept RS256
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("beklenmeyen imza algoritması: %v (sadece RS256 kabul edilir)", token.Header["alg"])
		}
		return publicKey, nil
	})
	if err == nil && token.Valid {
		// Validate iat (issued at) and nbf (not before) claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if ok {
			now := time.Now().Unix()
			clockSkewSeconds := int64(m.Params.GetInt64("crypto.clock_skew_seconds"))
			if clockSkewSeconds == 0 {
				clockSkewSeconds = 300 // Default 5 minutes tolerance
			}

			// Check iat (issued at) - token gelecekte oluşturulmuş olmamalı
			if iat, exists := claims["iat"].(float64); exists {
				if int64(iat) > now+clockSkewSeconds {
					// Token gelecekte oluşturulmuş, geçersiz
					c.Next()
					return
				}
			}

			// Check nbf (not before) - token henüz kullanıma hazır olmayabilir
			if nbf, exists := claims["nbf"].(float64); exists {
				if int64(nbf) > now+clockSkewSeconds {
					// Token henüz geçerli değil
					c.Next()
					return
				}
			}
		}

		userID := tokenhelper.ParseToken(token, "id").(string)
		c.Set("user_id", userID)
		userName := tokenhelper.ParseToken(token, "Name").(string)
		c.Set("user_name", userName)

		c.Set("actor",
			models.Profile{
				ID:       userID,
				FullName: userName,
			})
		c.Next()
	} else {
		c.Next()
	}
}
