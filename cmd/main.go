package main

import (
	health_http "url-shortener-api/internal/health/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "url-shortener-api/docs"
)

// @title URL Shortener API
// @version 1.0
// @description URL Shortener API with Gin
// @BasePath /
func main() {
	gin.SetMode(gin.ReleaseMode)

	router := gin.Default()
	router.SetTrustedProxies(nil)

	router.GET("/health", health_http.HealthApplication)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.Run(":3000")
}
