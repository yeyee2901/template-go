// Package handler contains the HTTP handlers
package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"templateminimum/handler/models"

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

// Greet gin handler
//
// @Summary Say hello to user
// @Tags API
// @Param X-Request-Id header string true "UUID format"
// @Param request body models.GreetRequest true "Request Body"
// @Router /greet [post]
func Greet(messageToSend string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// validate the incoming request
		var (
			req    models.GreetRequest
			reqErr models.InvalidRequestError
		)
		err := req.Validate(ctx)
		if err != nil {
			if errors.As(err, &reqErr) {
				// NOTE: define this response models somewhere else if its repeating
				response := gin.H{
					"status":  "bad_request",
					"message": "invalid request fields",
					"fields":  reqErr.Fields,
				}
				ctx.AbortWithStatusJSON(http.StatusBadRequest, response)
				return
			}

			slog.Error(
				"Greet request error",
				slog.String("request_id", ctx.GetHeader("X-Request-Id")),
				slog.String("error", err.Error()),
			)
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"status":  "internal_server_error",
				"message": "unknown error: " + err.Error(),
			})
			return
		}

		// NOTE: some business logic here
		completeMessage := messageToSend + " " + req.Name + " from " + req.From

		// OPTIMIZE: always use string concat first, because sprintf
		// produces overhead from the string template parsing.
		ctx.JSON(http.StatusOK, models.GreetResponse{
			Message: completeMessage,
		})
	}
}
