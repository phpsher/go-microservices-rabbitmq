package main

import (
	"auth-service/config"
	"auth-service/internal/broker"
	rest "auth-service/internal/delivery/rest"
	"auth-service/internal/service"
	"auth-service/internal/storage"
	"auth-service/pkg/logger"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/labstack/echo/v4"
)

func main() {
	cfg := config.MustLoad("../../config/config.yaml")

	logger := logger.SetupLogger(cfg)
	slog.SetDefault(logger)

	us := storage.NewUserStorage()

	rmq, err := broker.NewBroker(cfg.RabbitMQ.Url)
	if err != nil {
		slog.Error("failed to connect to rabbitmq", "error", err)
		return
	}
	defer rmq.Close()

	jwtSvc := service.NewJWTService(cfg)
	authSvc := service.NewAuthService(us, jwtSvc, rmq, cfg)
	authHandler := &rest.AuthHandler{AuthService: authSvc}

	e := echo.New()
	e.HideBanner = true

	api := e.Group("/api/v1")
	auth := api.Group("/auth")

	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)

	api.GET("/health", func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)

	go func() {
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		slog.Error("failed to shutdown server", "error", err)
	}
}
