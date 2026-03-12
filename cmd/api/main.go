package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/as4023755/simple_api_project/internal/config"
)

func main() {
	cfg := config.Mustload()

	//router setup
	ro := http.NewServeMux()
	ro.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("api"))
	})
	//server setup
	server := http.Server{
		Addr:    cfg.Addr,
		Handler: ro,
	}
	slog.Info("SERVER STARTED ")

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal("server not working")
		}
	}()
	<-done
	slog.Info("shut down the server")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := server.Shutdown(ctx)
	if err != nil {
		slog.Error("failed to shut down", slog.String("error:", err.Error()))
	}
	slog.Info("server shutdiwn succesfully")
}
