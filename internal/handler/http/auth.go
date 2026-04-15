package http

import (
	"crypto/subtle"
	"encoding/base64"
	stdhttp "net/http"
	"strings"
)

func BasicAuthMiddleware(username, password string) func(stdhttp.Handler) stdhttp.Handler {
	return func(next stdhttp.Handler) stdhttp.Handler {
		return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			if !ValidateBasicCredentials(r, username, password) {
				w.WriteHeader(stdhttp.StatusUnauthorized)
				_, _ = w.Write([]byte("unauthorized"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func ValidateBasicCredentials(r *stdhttp.Request, expectedUser, expectedPass string) bool {
	user, pass, ok := r.BasicAuth()
	if ok {
		return safeEqual(user, expectedUser) && safeEqual(pass, expectedPass)
	}

	raw := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(strings.ToLower(raw), "basic ") {
		return false
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(raw[6:]))
	if err != nil {
		return false
	}
	pair := string(decoded)
	idx := strings.IndexByte(pair, ':')
	if idx < 0 {
		return false
	}
	return safeEqual(pair[:idx], expectedUser) && safeEqual(pair[idx+1:], expectedPass)
}

func safeEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
