package gateway

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"

	userv1 "github.com/ipuppet/aqua/server/gen/go/aqua/user/v1"
)

func TestNewServeMuxEmitsZeroValueFields(t *testing.T) {
	mux := NewServeMux()
	mux.Handle(http.MethodGet, runtime.MustPattern(runtime.NewPattern(1, []int{2, 0}, []string{"user"}, "")),
		func(w http.ResponseWriter, r *http.Request, _ map[string]string) {
			_, outbound := runtime.MarshalerForRequest(mux, r)
			if err := outbound.NewEncoder(w).Encode(&userv1.User{}); err != nil {
				t.Errorf("encode response: %v", err)
			}
		})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/user", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	for _, field := range []string{"gender", "lock"} {
		if value, ok := body[field]; !ok || value != float64(0) {
			t.Errorf("field %q = %v (present=%v), want 0", field, value, ok)
		}
	}
}
