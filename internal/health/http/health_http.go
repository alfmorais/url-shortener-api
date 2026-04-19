package health_http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthApplication godoc
// @Summary Health check da aplicação
// @Description Verifica se a API está rodando
// @Tags Health
// @Produce json
// @Success 200 {object} health_entity.HealthEntity
// @Router /health [get]
func HealthApplication(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
