package httpapi

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
)

func TestProbes(t *testing.T) {
	for _, tc := range []struct {
		path    string
		failure bool
		code    int
		body    string
	}{
		{"/livez", true, 200, `{"status":"alive"}`},
		{"/readyz", false, 200, `{"status":"ready"}`},
		{"/readyz", true, 503, `{"status":"unavailable"}`},
	} {
		t.Run(tc.path, func(t *testing.T) {
			called := false
			h := probes(func(ctx context.Context) error {
				called = true
				if _, ok := ctx.Deadline(); !ok {
					t.Fatal("missing deadline")
				}
				if tc.failure {
					return errors.New("private database detail")
				}
				return nil
			})
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
			if w.Code != tc.code || w.Body.String() != tc.body || called != (tc.path == "/readyz") || w.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("unexpected response: %v %s, called=%v", w.Code, w.Body, called)
			}
		})
	}
}
