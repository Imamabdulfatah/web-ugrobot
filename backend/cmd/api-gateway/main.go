package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func proxyHandler(target string) gin.HandlerFunc {
	url, err := url.Parse(target)
	if err != nil {
		log.Fatalf("Invalid target URL: %s", target)
	}
	proxy := httputil.NewSingleHostReverseProxy(url)

	return func(c *gin.Context) {
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}

func main() {
	r := gin.Default()

	// CORS Configuration
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	r.Use(cors.New(config))

	// Define backend service URLs
	authServiceURL := "http://localhost:8081"
	infoServiceURL := "http://localhost:8082"
	penelitianServiceURL := "http://localhost:8083"
	modulServiceURL := "http://localhost:8084"

	// Routing logic
	r.Any("/api/*path", func(c *gin.Context) {
		path := c.Request.URL.Path

		if strings.HasPrefix(path, "/api/information") || strings.HasPrefix(path, "/api/lab-schedules") {
			proxyHandler(infoServiceURL)(c)
		} else if strings.HasPrefix(path, "/api/penelitian") {
			proxyHandler(penelitianServiceURL)(c)
		} else if strings.HasPrefix(path, "/api/modul") {
			proxyHandler(modulServiceURL)(c)
		} else if strings.HasPrefix(path, "/api/dashboard/stats") || 
				  strings.HasPrefix(path, "/api/users") || 
				  strings.HasPrefix(path, "/api/profile") || 
				  strings.HasPrefix(path, "/api/login") || 
				  strings.HasPrefix(path, "/api/register") || 
				  strings.HasPrefix(path, "/api/auth") ||
				  strings.HasPrefix(path, "/api/blogs") {
			proxyHandler(authServiceURL)(c)
		} else {
			c.JSON(http.StatusNotFound, gin.H{"error": "Endpoint not found on API Gateway"})
		}
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("API Gateway running on port %s", port)
	r.Run(":" + port)
}
