package utils

import (
	"net/http"
	"os"
	"strconv"

	"golang.org/x/time/rate"
)

func getEnvInt(key string, fallback int) int {
	if val := os.Getenv(key); val != "" {
		if num, err := strconv.Atoi(val); err == nil {
			return num
		}
	}
	return fallback
}

var limiter = rate.NewLimiter(
	rate.Limit(getEnvInt("RATE_LIMIT", 1000000)),
	getEnvInt("RATE_BURST", 100),
)

func RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow() {
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
