package pkg

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// HealthHandler, Kubernetes readiness/liveness probe'larının çağırdığı endpoint.
// Bilerek veritabanına bakmaz: süreç ayaktaysa 200 döner.
func HealthHandler(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}
