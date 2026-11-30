package pkg

import "os"

// GetEnv, ortam değişkeni boşsa fallback değeri döner.
func GetEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
