package auth

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func newRouter(token string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequireToken(token))
	r.GET(HealthPath, func(c *gin.Context) { c.Status(http.StatusNoContent) })
	r.POST("/v1/send", func(c *gin.Context) { c.Status(http.StatusCreated) })
	r.POST("/v1/unregister/:number", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	return r
}

func do(r *gin.Engine, method, path, authHeader string) int {
	req := httptest.NewRequest(method, path, nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

func TestRequireTokenRejectsMissingOrWrongToken(t *testing.T) {
	r := newRouter("s3cret")
	cases := []struct {
		name, method, path, header string
	}{
		{"send without token", http.MethodPost, "/v1/send", ""},
		{"unregister without token", http.MethodPost, "/v1/unregister/+15550100", ""},
		{"wrong token", http.MethodPost, "/v1/send", "Bearer nope"},
		{"token without Bearer prefix", http.MethodPost, "/v1/send", "s3cret"},
		{"basic auth scheme", http.MethodPost, "/v1/send", "Basic czNjcmV0"},
		{"token prefix only", http.MethodPost, "/v1/send", "Bearer s3cre"},
	}
	for _, tc := range cases {
		if got := do(r, tc.method, tc.path, tc.header); got != http.StatusUnauthorized {
			t.Errorf("%s: got %d, want 401", tc.name, got)
		}
	}
}

func TestRequireTokenAllowsCorrectToken(t *testing.T) {
	r := newRouter("s3cret")
	if got := do(r, http.MethodPost, "/v1/send", "Bearer s3cret"); got != http.StatusCreated {
		t.Fatalf("got %d, want 201", got)
	}
}

func TestHealthNeedsNoToken(t *testing.T) {
	r := newRouter("s3cret")
	if got := do(r, http.MethodGet, HealthPath, ""); got != http.StatusNoContent {
		t.Fatalf("got %d, want 204", got)
	}
}

func TestEmptyTokenRejectsRequests(t *testing.T) {
	r := newRouter("")
	for _, header := range []string{"", "Bearer ", "Bearer s3cret"} {
		if got := do(r, http.MethodPost, "/v1/send", header); got != http.StatusUnauthorized {
			t.Fatalf("got %d, want 401", got)
		}
	}
	if got := do(r, http.MethodGet, HealthPath, ""); got != http.StatusNoContent {
		t.Fatalf("got %d, want 204", got)
	}
}

func TestCheckExposure(t *testing.T) {
	cases := []struct {
		addr, token string
		wantErr     bool
	}{
		{"127.0.0.1", "", true},
		{"localhost", "", true},
		{"::1", "", true},
		{"[::1]", "", true},
		{"0.0.0.0", "", true},
		{"", "", true},
		{"::", "", true},
		{"10.0.0.5", "", true},
		{"127.0.0.1", "s3cret", false},
		{"localhost", "s3cret", false},
		{"::1", "s3cret", false},
		{"0.0.0.0", "s3cret", false},
		{"10.0.0.5", "s3cret", false},
	}
	for _, tc := range cases {
		err := CheckExposure(tc.addr, tc.token)
		if (err != nil) != tc.wantErr {
			t.Errorf("CheckExposure(%q, %q) error = %v, wantErr %v", tc.addr, tc.token, err, tc.wantErr)
		}
	}
}

func TestHostWorksWithJoinHostPort(t *testing.T) {
	cases := map[string]string{
		"[::1]":     "[::1]:8080",
		"::1":       "[::1]:8080",
		"127.0.0.1": "127.0.0.1:8080",
		"0.0.0.0":   "0.0.0.0:8080",
	}
	for in, want := range cases {
		if got := net.JoinHostPort(Host(in), "8080"); got != want {
			t.Errorf("JoinHostPort(Host(%q)) = %q, want %q", in, got, want)
		}
	}
}

func TestLocalCallHost(t *testing.T) {
	cases := map[string]string{
		"":          "127.0.0.1",
		"0.0.0.0":   "127.0.0.1",
		"::":        "127.0.0.1",
		"[::]":      "127.0.0.1",
		"127.0.0.1": "127.0.0.1",
		"127.0.0.2": "127.0.0.2",
		"::1":       "::1",
		"[::1]":     "::1",
		"localhost": "localhost",
		"10.0.0.5":  "10.0.0.5",
	}
	for in, want := range cases {
		if got := LocalCallHost(in); got != want {
			t.Errorf("LocalCallHost(%q) = %q, want %q", in, got, want)
		}
	}
}
