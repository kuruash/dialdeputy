package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kuruash/dialdeputy/internal/config"
	"github.com/kuruash/dialdeputy/internal/voice"
)

func main() {
	if err := run(); err != nil {
		slog.Error("gateway failed", "error", err)
		os.Exit(1)
	}
}

func routes(cfg config.Config, relay *voice.Relay) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health/ready", voice.Ready)
	mux.Handle("/twilio/voice", voice.NewVoiceWebhook(cfg))
	mux.Handle("/twilio/relay", relay)
	return mux
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	relay := voice.NewRelay(cfg, voice.FixedResponder{})
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           routes(cfg, relay),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", server.Addr, err)
	}
	slog.Info("gateway listening", "address", server.Addr)
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.Serve(listener)
	}()

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve HTTP: %w", err)
	case <-ctx.Done():
		stop()
		slog.Info("shutting down gateway")
		timeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		httpDone := make(chan error, 1)
		go func() { httpDone <- server.Shutdown(timeout) }()
		return errors.Join(relay.Shutdown(timeout), <-httpDone)
	}
}
