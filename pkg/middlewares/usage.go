package middlewares

import (
	"net/http"

	"github.com/theyashdhiman04/PineX/pkg/usage"
)

func UsageCount(store usage.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if store != nil {
				if key := r.Header.Get("x-api-key"); key != "" {
					_ = store.IncrRequests(key, 1)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
