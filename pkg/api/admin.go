package api

import (
	"encoding/json"
	"net/http"

	"github.com/theyashdhiman04/PineX/pkg/usage"
)

func HandleUsage(store usage.Store, adminKey string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if adminKey != "" {
			if r.Header.Get("x-admin-key") != adminKey {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		} else {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		key := r.URL.Query().Get("key")
		if key == "" {
			http.Error(w, "missing key", http.StatusBadRequest)
			return
		}
		u, err := store.Get(key)
		if err != nil {
			http.Error(w, "store error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(u)
	}
}
