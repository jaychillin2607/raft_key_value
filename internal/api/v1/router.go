package v1

import (
	"net/http"

	"github.com/jaychillin2607/raft_key_value/internal/middleware/logger"
	"go.uber.org/zap"
)

var Logger *zap.Logger = logger.GetLogger()

var mux *http.ServeMux

func NewServeMux() *http.ServeMux {
	mux = http.NewServeMux()
	mux.HandleFunc("GET /key", Get)
	mux.HandleFunc("PUT /key", Set)
	mux.HandleFunc("DELETE /key", Delete)
	mux.HandleFunc("GET /store-size", Size)

	return mux
}
