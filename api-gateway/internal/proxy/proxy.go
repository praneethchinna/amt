package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// ReverseProxy creates a transparent proxy to the given downstream URL, rewriting the /amt prefix
func ReverseProxy(targetURL string) gin.HandlerFunc {
	remote, err := url.Parse(targetURL)
	if err != nil {
		panic("invalid downstream target URL")
	}

	proxy := httputil.NewSingleHostReverseProxy(remote)

	// Custom Director to rewrite paths (e.g., /amt/xyz -> /api/xyz)
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		// Rewrite path: /amt to /api since auth-service relies on /api prefix
		req.URL.Path = strings.Replace(req.URL.Path, "/amt", "/api", 1)
		req.Host = remote.Host
	}

	return func(c *gin.Context) {
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}
