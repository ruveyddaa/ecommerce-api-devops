package server

import (
	_ "tesodev-korpes/docs"
	"tesodev-korpes/pkg"
	"tesodev-korpes/pkg/middleware"

	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// New, iki servisin de kullandığı ortak Echo kurulumunu döner:
// middleware'ler, swagger ve /health.
func New() *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.CorrelationIdMiddleware())
	e.Use(middleware.LoggingMiddleware)
	e.Use(middleware.RecoveryMiddleware)
	e.Use(middleware.ErrorHandler())
	e.GET("/swagger/*", echoSwagger.WrapHandler)
	e.GET("/health", pkg.HealthHandler)
	return e
}
