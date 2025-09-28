package middleware

import (
	"net/http"

	"github.com/rs/zerolog/log"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func Logger(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		h.ServeHTTP(rec, r)
		if rec.status != http.StatusOK {

			log.Debug().Msgf("[HTTP %d] %s %s (RemoteAddr=%s, UA=%s)",
				rec.status,
				r.Method,
				r.URL.Path,
				r.RemoteAddr,
				r.UserAgent(),
			)
		}
	})
}
