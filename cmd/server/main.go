package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jaychillin2607/raft_key_value/internal/api/common"
	v1 "github.com/jaychillin2607/raft_key_value/internal/api/v1"
	"github.com/jaychillin2607/raft_key_value/internal/middleware"
	"github.com/jaychillin2607/raft_key_value/internal/middleware/logger"
	"go.uber.org/zap"
)

const PORT string = ":8080"

var Logger *zap.Logger
var Server *http.Server

func shutdown() error {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	Logger.Info("Stopping server!")

	if err := Server.Shutdown(ctx); err != nil {
		Logger.Error("Error while server shutdown")
		return err
	}
	if err := v1.KVStore.Close(); err != nil {
		Logger.Error("Error closing key-value store")
		return err
	}
	return nil
}

func exit(done chan struct{}) {
	defer close(done)
	defer Logger.Sync()

	interruptChan := make(chan os.Signal, 1)
	signal.Notify(interruptChan, syscall.SIGTERM, syscall.SIGINT)
	<-interruptChan
	Logger.Info("Stopping service!")
	err := shutdown()
	if err != nil {
		panic(err)
	}
	Logger.Info("Service stopped successfully!")
}

func init() {
	Logger = logger.GetLogger()
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)

	msg := struct {
		Message string `json:"message"`
	}{
		Message: "success",
	}
	messageByte, _ := common.StringifyJson(msg)
	fmt.Fprint(w, string(messageByte))
}

func startServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthCheck)

	v1Mux := v1.NewServeMux()
	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", v1Mux))

	Server = &http.Server{
		Addr:    PORT,
		Handler: middleware.APIRequestLogger(mux),
	}

	Logger.Info("Starting Server at " + PORT)
	if err := Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		Logger.Error("server error", zap.Error(err))
	}
}

func main() {
	Logger.Info("Starting the service!")
	done := make(chan struct{})

	go exit(done)
	go startServer()

	<-done
}
