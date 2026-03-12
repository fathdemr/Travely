package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"travely/api/apiroots"
	"travely/api/apiroots_pub"
	"travely/config"
	"travely/middlewares"

	"github.com/gin-gonic/contrib/cors"
	"github.com/gin-gonic/contrib/gzip"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func InitApi() {
	fmt.Println("API is initializing...")
	var err error
	app := gin.Default()
	app.Use(gzip.Gzip(gzip.DefaultCompression))
	app.ForwardedByClientIP = true

	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true

	corsConfig.AllowedHeaders = []string{
		"Origin",           // İstek yapılan kaynağı (domain, port) belirtir.
		"Authorization",    // Kimlik doğrulama bilgileri taşır (Bearer Token, Basic Auth vb.).
		"Content-Type",     // İstek veya yanıt içeriğinin türünü belirtir (application/json, text/html vb.).
		"Bilet",            // Özel bir kimlik doğrulama veya yetkilendirme başlığı olabilir.
		"ApiKey",           // API erişimi için kullanılan anahtar.
		"ApiSecret",        // API erişimi için gizli anahtar.
		"X-Forwarded-For",  // İstek yapan istemcinin gerçek IP adresini taşır (proxy arkasındaysa).
		"X-Real-Ip",        // Genellikle istemcinin gerçek IP adresini belirlemek için kullanılır.
		"User-Agent",       // İstek yapan cihazın veya tarayıcının bilgisini taşır (örn. Chrome, Postman).
		"Referer",          // Kullanıcının hangi sayfadan geldiğini gösterir.
		"Accept-Language",  // İstemcinin tercih ettiği dil ayarlarını içerir.
		"Accept-Encoding",  // Sunucunun hangi sıkıştırma formatlarını (gzip, deflate vb.) desteklediğini gösterir.
		"Cache-Control",    // Önbellekleme politikasını belirtir.
		"Connection",       // Bağlantının nasıl yönetileceğini belirler (keep-alive, close vb.).
		"DNT",              // "Do Not Track" talebi, kullanıcının izlenmek istemediğini belirtir.
		"X-Requested-With", // İsteğin AJAX olup olmadığını belirlemek için kullanılır.
		"Sec-Fetch-Site",   // İsteğin hangi siteden yapıldığını gösterir (same-origin, cross-site vb.).
		"Sec-Fetch-Mode",   // İsteğin türünü belirtir (cors, no-cors vb.).
		"Sec-Fetch-Dest",   // Kaynağın hangi amaçla yüklendiğini gösterir (document, script vb.).
		"X-Device-Id",      // İstemcinin cihaz ID’sini belirtmek için özel bir başlık.
		"X-Device-Model",   // İstemcinin cihaz modelini belirtmek için özel bir başlık.
		"X-OS-Version",     // İşletim sistemi sürümünü belirten özel bir başlık.
		"X-Client-Version", // Mobil uygulama istemcisinin sürümünü belirten başlık.
		"X-Platform",       // İstemcinin hangi platformdan geldiğini belirtir (iOS, Android, Web).
		"X-Timezone",       // İstemcinin bulunduğu zaman dilimini belirtir.
		"X-Session-Id",     // Kullanıcının oturum bilgisini taşır.
		"X-App-Id",         // Mobil veya web uygulamasının kimliğini belirtir.
	}
	corsConfig.AllowedMethods = []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"}
	app.Use(cors.New(corsConfig))
	app.Use(headersByRequestURI())
	app.Use(middlewares.CspMiddleware())

	middleWares := middlewares.New(config.DB, config.Params)
	//app.Use(middlewares.AppendApiLog) Log için bir middleware yazılabilir.

	// Public api. Token kontrolü olmayacak.
	exApi := app.Group("/exapi", middleWares.CheckTokenWithoutAbort)
	apiroots_pub.ProfileRoot(exApi)

	// Private api. Token kontrolü yapılacak.
	api := app.Group("/api", middleWares.CheckToken)
	apiroots.RouteRoot(api)

	app.GET("/api_docs_v1/*any", gin.BasicAuth(gin.Accounts{
		config.Params.GetString("swagger.user_name"): config.Params.GetString("swagger.password"),
	}), ginSwagger.WrapHandler(swaggerFiles.Handler))
	if config.Params.GetString("environment") == "test" {
		app.GET("", func(c *gin.Context) {
			location := url.URL{Path: "/api_docs_v1/index.html"}
			c.Redirect(http.StatusFound, location.RequestURI())
		})
	}

	app.Use(middlewares.TimeoutMiddleware())
	port := "8080"
	err = app.Run(":" + port)
	if err != nil {
		log.Println(err)
	}
}

// No Cache setup
func headersByRequestURI() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "max-age=0")
		if c.Request.Method == "POST" {
			jsonData, err := io.ReadAll(c.Request.Body)
			if err != nil {
				fmt.Println(err.Error())
			}
			c.Request.Body = io.NopCloser(bytes.NewBuffer(jsonData))
		}
	}
}
