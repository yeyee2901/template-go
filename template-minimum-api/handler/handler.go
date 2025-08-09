package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CheckHealth gin handler
//
// @Summary Check health of the server
// @Tags Health
// @Router /health [get]
func CheckHealth(e *gin.Engine) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		routes := e.Routes()
		registeredRoutes := make([]string, len(routes))
		for i := range routes {
			registeredRoutes[i] = routes[i].Method + " " + routes[i].Path
		}

		ctx.JSON(http.StatusOK, gin.H{
			"mode": gin.Mode(),
			"server": map[string]any{
				"registeredRoutes": registeredRoutes,
			},
		})
	}
}
