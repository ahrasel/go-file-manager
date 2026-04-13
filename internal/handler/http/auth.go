package http

import (
	"crypto/subtle"
	stdhttp "net/http"
)

func BasicAuthMiddleware(username, password string) func(stdhttp.Handler) stdhttp.Handler {
	realm := `Basic realm="go-file-manager"`
	return func(next stdhttp.Handler) stdhttp.Handler {
		return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			user, pass, ok := r.BasicAuth()
			if !ok || !safeEqual(user, username) || !safeEqual(pass, password) {
				w.Header().Set("WWW-Authenticate", realm)
				w.WriteHeader(stdhttp.StatusUnauthorized)
				_, _ = w.Write([]byte("unauthorized"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func safeEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
