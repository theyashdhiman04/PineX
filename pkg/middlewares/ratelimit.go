package middlewares

import (
	"net/http"
	"strconv"

	"github.com/theyashdhiman04/PineX/pkg/ratelimit"
	"github.com/theyashdhiman04/PineX/pkg/telemetry"
)

func RateLimit(l ratelimit.Limiter, m *telemetry.Metrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("x-api-key")
			if key == "" {
				if m != nil && m.ReqErrors != nil {
					m.ReqErrors.WithLabelValues(r.URL.Path, r.Method, strconv.Itoa(http.StatusTooManyRequests), "none").Inc()
				}
				http.Error(w, "rate limited", http.StatusTooManyRequests)
				return
			}

			if !l.Allow(key) {
				if m != nil && m.ReqErrors != nil {
					m.ReqErrors.WithLabelValues(r.URL.Path, r.Method, strconv.Itoa(http.StatusTooManyRequests), "none").Inc()
				}
				http.Error(w, "rate limited", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
