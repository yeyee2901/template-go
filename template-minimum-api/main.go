package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"templateminimum/config"
	"templateminimum/docs"
	"templateminimum/handler"
	"templateminimum/middleware"

	"github.com/gin-gonic/gin"
	"gopkg.in/natefinch/lumberjack.v2"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/swaggo/swag"
)

// @title Gateway SNAP B2B2C API
// @version 1.0
// @BasePath /
// @description.markdown

func main() {
	cfg := setupConfigFile()

	// NOTE: setup gin
	ginEngine := gin.New()
	ginEngine.HandleMethodNotAllowed = true

	// MIDDLEWARES ----
	ginEngine.Use(middleware.PanicRecovery())
	// MIDDLEWARES ----

	registerRoutes(ginEngine)

	// NOTE: optionally set swagger if running on dev mode
	if gin.Mode() != gin.ReleaseMode {
		setupSwagger(cfg.Server.Address, ginEngine, docs.SwaggerInfo)
	}

	// NOTE: run the server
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

	if cfg.Server.Mode == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	lj := lumberjack.Logger{
		Filename:  cfg.Server.Logfile,
		MaxAge:    7,
		LocalTime: true,
		Compress:  true,
	}

	level := slog.LevelDebug
	if gin.Mode() == gin.ReleaseMode {
		level = slog.LevelInfo
	}

	logger := slog.New(slog.NewJSONHandler(&lj, &slog.HandlerOptions{Level: level}))

	slog.SetDefault(logger)
	return cfg
}

func registerRoutes(e *gin.Engine) {
	e.GET("/health", handler.CheckHealth(e))
	e.POST("/greet", handler.Greet("Moshi moshi"))
}

func setupSwagger(listenerAddr string, e *gin.Engine, swaggerInfo *swag.Spec) {
	swaggerInfo.Host = listenerAddr
	swaggerInfo.Schemes = []string{"http", "https"}
	e.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
