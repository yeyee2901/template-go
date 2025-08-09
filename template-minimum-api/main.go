package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"gopkg.in/natefinch/lumberjack.v2"
	"templateminimum/config"
	"templateminimum/handler"
)

func main() {
	cfg := setupConfigFile()

	// NOTE: setup gin
	ginEngine := gin.New()
	ginEngine.HandleMethodNotAllowed = true

	// add custom recovery to log
	ginEngine.Use(gin.CustomRecovery(func(c *gin.Context, err any) {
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
	}))

	// populate the routes
	registerRoutes(ginEngine)

	srv := http.Server{
		Addr:              cfg.Server.Address,
		Handler:           ginEngine,
		ReadTimeout:       time.Duration(cfg.Server.TimeoutSeconds) * time.Second,
		ReadHeaderTimeout: time.Duration(cfg.Server.TimeoutSeconds) * time.Second,
		WriteTimeout:      time.Duration(cfg.Server.TimeoutSeconds) * time.Second,
	}

	slog.Info("Server running on: " + srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("HTTP SERVER ERROR", slog.String("error", err.Error()))
	}

	slog.Error("HTTP SERVER ERROR", slog.String("error", "server exited unexpectedly"))
	os.Exit(1)
}

func setupConfigFile() *config.Config {
	cfg := config.MustLoadConfig("config/config.yaml")

	lj := lumberjack.Logger{
		Filename:  cfg.Server.Logfile,
		MaxAge:    7,
		LocalTime: true,
		Compress:  true,
	}
	level := slog.LevelDebug
	if cfg.Server.Mode == "production" {
		level = slog.LevelInfo
	}

	logger := slog.New(slog.NewJSONHandler(&lj, &slog.HandlerOptions{Level: level}))

	slog.SetDefault(logger)
	return cfg
}

func registerRoutes(e *gin.Engine) {
	e.GET("/health", handler.CheckHealth(e))
}
