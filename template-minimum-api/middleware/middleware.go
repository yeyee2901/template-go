package middleware

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// PanicRecovery returns a handler that handles recovery
//
// usage:
//   - ginEngine.Use(middleware.PanicRecovery())
func PanicRecovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, err any) {
		slog.Error("FATAL ERROR",
			slog.String("error", fmt.Sprintf("fatal: %v", err)),
		)

		// if not aborted yet, abort it to prevent further handler calls
		if !c.IsAborted() {
			c.Abort()
		}

		// only write body if not yet written
		if !c.Writer.Written() {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    "internal",
				"message": "internal server error",
			})
		}
	})
}
