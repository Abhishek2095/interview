package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/Abhishek2095/interview/pkg/logger"
)

func Recovery(log logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					stack := debug.Stack()
					log.Error("panic recovered",
						"error", err,
						"method", r.Method,
						"path", r.URL.Path,
						"stack", string(stack),
					)
					// NOTE: if the handler already called WriteHeader or Write before
					// panicking, the response headers are already flushed and this
					// http.Error will produce a malformed response. There is no
					// reliable way to detect this in Go's net/http.
					http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
