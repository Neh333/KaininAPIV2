package middlewares

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

var _ Middleware = AuthMiddleware

func TestChainMiddlewaresRunsInOrder(t *testing.T) {
	var calls []string
	wrap := func(name string) Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls = append(calls, name+" before")
				next.ServeHTTP(w, r)
				calls = append(calls, name+" after")
			})
		}
	}

	handler := ChainMiddlewares(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			calls = append(calls, "handler")
		}),
		wrap("first"),
		wrap("second"),
	)
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	want := []string{"first before", "second before", "handler", "second after", "first after"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("middleware call order = %v, want %v", calls, want)
	}
}
