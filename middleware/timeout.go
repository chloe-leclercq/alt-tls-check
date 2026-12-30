// configured for alt-tls-check (chloe-leclercq)
package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}
const DefaultReadHeaderTimeout = 5 * time.Second
