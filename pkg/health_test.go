package pkg

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestHealthHandler(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := HealthHandler(c); err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("beklenen 200, gelen %d", rec.Code)
	}
	if want := `{"status":"ok"}`; rec.Body.String() != want+"\n" {
		t.Fatalf("beklenen %s, gelen %s", want, rec.Body.String())
	}
}

func TestSkipper(t *testing.T) {
	cases := []struct {
		method, path string
		skip         bool
	}{
		{http.MethodGet, "/health", true},            // probe token'sız geçmeli
		{http.MethodPost, "/customer/login", true},   // login herkese açık
		{http.MethodPost, "/customer/create", true},  // kayıt herkese açık
		{http.MethodGet, "/swagger/index.html", true},
		{http.MethodGet, "/customer/list", false},    // korumalı
		{http.MethodGet, "/customer/login", false},   // sadece POST açık
	}

	e := echo.New()
	for _, tc := range cases {
		c := e.NewContext(httptest.NewRequest(tc.method, tc.path, nil), httptest.NewRecorder())
		c.SetPath(tc.path)
		if got := Skipper(c); got != tc.skip {
			t.Errorf("%s %s: beklenen skip=%v, gelen %v", tc.method, tc.path, tc.skip, got)
		}
	}
}

func TestGetEnv(t *testing.T) {
	t.Setenv("TEST_KEY", "deger")
	if got := GetEnv("TEST_KEY", "varsayilan"); got != "deger" {
		t.Errorf("beklenen deger, gelen %s", got)
	}
	if got := GetEnv("OLMAYAN_KEY", "varsayilan"); got != "varsayilan" {
		t.Errorf("beklenen varsayilan, gelen %s", got)
	}
}
