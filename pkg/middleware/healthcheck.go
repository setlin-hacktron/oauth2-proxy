package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/justinas/alice"
)

func NewHealthCheck(proxyPrefix string, paths, userAgents []string) alice.Constructor {
	return func(next http.Handler) http.Handler {
		return healthCheck(proxyPrefix, paths, userAgents, next)
	}
}

func healthCheck(proxyPrefix string, paths, userAgents []string, next http.Handler) http.Handler {
	// Use a map as a set to check health check paths
	pathSet := make(map[string]struct{})
	for _, path := range paths {
		pathSet[path] = struct{}{}
	}

	// Use a map as a set to check health check paths
	userAgentSet := make(map[string]struct{})
	for _, userAgent := range userAgents {
		userAgentSet[userAgent] = struct{}{}
	}

	return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		if isHealthCheckRequest(proxyPrefix, pathSet, userAgentSet, req) {
			rw.WriteHeader(http.StatusOK)
			fmt.Fprintf(rw, "OK")
			return
		}

		next.ServeHTTP(rw, req)
	})
}

func isHealthCheckRequest(proxyPrefix string, paths, userAgents map[string]struct{}, req *http.Request) bool {
	if _, ok := paths[req.URL.EscapedPath()]; ok {
		return true
	}
	if proxyPrefix != "" && (strings.HasPrefix(req.URL.EscapedPath(), proxyPrefix) || strings.HasPrefix(req.URL.Path, proxyPrefix)) {
		return false
	}
	if _, ok := userAgents[req.Header.Get("User-Agent")]; ok {
		return true
	}
	return false
}
