package middlewares

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// CspMiddleware CSP (Content Security Policy) middleware
// XSS ve injection saldırılarına karşı koruma sağlar
func CspMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// CSP politikası tanımları
		cspPolicy := []string{
			"default-src 'self'", // Varsayılan: sadece kendi domain
			// Script'ler: Swagger, Lottie player ve Payten için
			"script-src 'self' 'unsafe-inline' 'unsafe-eval' https://unpkg.com https://*.merchantsafeunipay.com https://merchantsafeunipay.com",
			// CSS: inline stiller, Google Fonts ve Payten için
			"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com https://*.merchantsafeunipay.com https://merchantsafeunipay.com",
			// Resimler: kendi domain, data URI, HTTPS, blob, CDN, CloudFront ve S3
			"img-src 'self' data: https: blob: https://yakitmatik.b1cdn.com https://d3k4825urnn825.cloudfront.net https://s3.eu-central-1.amazonaws.com",
			// Fontlar: kendi domain, data URI ve Google Fonts
			"font-src 'self' data: https://fonts.gstatic.com",
			// API çağrıları: kendi domain, Payten API, CDN, CloudFront ve S3
			"connect-src 'self' https://*.merchantsafeunipay.com https://merchantsafeunipay.com https://test.merchantsafeunipay.com https://yakitmatik.b1cdn.com https://d3k4825urnn825.cloudfront.net https://s3.eu-central-1.amazonaws.com",
			// Medya dosyaları: kendi domain, CDN, CloudFront ve S3 (Lottie JSON animasyonları)
			"media-src 'self' https://yakitmatik.b1cdn.com https://d3k4825urnn825.cloudfront.net https://s3.eu-central-1.amazonaws.com",
			"object-src 'none'", // Flash vb. engelle
			// Frame: Payten 3D sayfaları iframe kullanabilir
			"frame-src 'self' https://*.merchantsafeunipay.com https://merchantsafeunipay.com https://test.merchantsafeunipay.com",
			"frame-ancestors 'none'", // Bu site başka sitede iFrame'de kullanılamaz (clickjacking koruması)
			"base-uri 'self'",        // Base URL kısıtlaması
			"form-action 'self' https://*.merchantsafeunipay.com https://merchantsafeunipay.com https://test.merchantsafeunipay.com", // Form action: Payten'e POST için
			"upgrade-insecure-requests", // HTTP'yi HTTPS'e yükselt
		}

		// CSP header'ı oluştur
		cspHeader := strings.Join(cspPolicy, "; ")

		// CSP header'larını ekle
		c.Header("Content-Security-Policy", cspHeader)
		c.Header("X-Content-Security-Policy", cspHeader) // Eski tarayıcılar için
		c.Header("X-WebKit-CSP", cspHeader)              // WebKit tabanlı tarayıcılar için

		// Ek güvenlik header'ları
		c.Header("X-Frame-Options", "DENY")                                        // iFrame koruması
		c.Header("X-Content-Type-Options", "nosniff")                              // MIME type sniffing koruması
		c.Header("X-XSS-Protection", "1; mode=block")                              // XSS filtresi aktif
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")             // Referrer politikası
		c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=()") // İzin politikaları

		c.Next()
	}
}
