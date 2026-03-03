package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Abhishek2095/interview/internal/platform/middleware"
	"github.com/stretchr/testify/assert"
)

func headerMiddleware(val string) middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Add("X-Order", val)
			next.ServeHTTP(w, r)
		})
	}
}

func TestChain(t *testing.T) {
	t.Run("no middlewares", func(t *testing.T) {
		inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})

		h := middleware.Chain(inner)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("execution order", func(t *testing.T) {
		inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Add("X-Order", "H")
		})

		h := middleware.Chain(inner, headerMiddleware("A"), headerMiddleware("B"))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

		// Chain applies first=outermost: A wraps B wraps inner
		// Execution: A adds "A", B adds "B", handler adds "H"
		assert.Equal(t, []string{"A", "B", "H"}, rec.Header().Values("X-Order"))
	})
}
