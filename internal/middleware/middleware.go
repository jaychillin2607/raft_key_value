package middleware

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

const timeLayout = "2006-01-02T15:04:05.000Z0700"

func APIRequestLogger(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		statusCode := http.StatusOK
		start := time.Now()
		h.ServeHTTP(w, r)
		fmt.Fprintf(os.Stderr, "%s\tINFO\t%s %s %d %s\n",
			time.Now().Format(timeLayout),
			r.Method, r.URL.Path, statusCode, time.Since(start))
	})
}
