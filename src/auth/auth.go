// Package auth protects the REST control API.
//
// The API can send messages as the enrolled account, read pending messages and
// unlink the device, so it must never be reachable without a credential. By
// default it listens on loopback only; binding it anywhere else requires an
// API_TOKEN that every request (except the health check) must present as a
// bearer token.
package auth

import (
	"crypto/subtle"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// DefaultListenAddr keeps the API off every non-loopback interface unless an
// operator opts in with LISTEN_ADDR.
const DefaultListenAddr = "127.0.0.1"

// HealthPath stays open so container health checks need no secret.
const HealthPath = "/v1/health"

// Host strips IPv6 brackets so the value can go to net.JoinHostPort.
func Host(addr string) string {
	return strings.Trim(addr, "[]")
}

// IsLoopback reports whether addr only accepts connections from this host.
// An empty address means "all interfaces" and is not loopback.
func IsLoopback(addr string) bool {
	host := Host(addr)
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// CheckExposure refuses to start an API that would be reachable from other
// hosts without a token.
func CheckExposure(listenAddr, token string) error {
	if token == "" && !IsLoopback(listenAddr) {
		return fmt.Errorf("LISTEN_ADDR %q is reachable from other hosts; set API_TOKEN or listen on %s", listenAddr, DefaultListenAddr)
	}
	return nil
}

// LocalCallHost is the host the process uses to call its own API: the listen
// address itself, or 127.0.0.1 when listening on every interface.
func LocalCallHost(listenAddr string) string {
	host := Host(listenAddr)
	if host == "" || host == "0.0.0.0" || host == "::" {
		return DefaultListenAddr
	}
	return host
}

// RequireToken rejects requests that do not carry "Authorization: Bearer
// <token>". With an empty token it does nothing: CheckExposure has already
// made sure the API is then only reachable over loopback.
func RequireToken(token string) gin.HandlerFunc {
	expected := []byte(token)
	return func(c *gin.Context) {
		if token == "" || c.Request.URL.Path == HealthPath {
			c.Next()
			return
		}
		header := c.GetHeader("Authorization")
		given, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || subtle.ConstantTimeCompare([]byte(given), expected) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Next()
	}
}
