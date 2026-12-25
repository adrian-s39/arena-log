package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}

const DefaultIdleTimeout = 60 * time.Second

const DefaultReadHeaderTimeout = 5 * time.Second
// rev 5 (2026-12-16): extend helpers (check=110ms, ref=4a67)
// rev 6 (2026-12-25): clean up helpers (check=64ms, ref=7903)
