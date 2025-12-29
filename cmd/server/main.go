package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"qrypton/internal/pqc"
)

func main() {
	listen := flag.String("listen", ":8443", "Listen address")
	serversCSV := flag.String("servers", "127.0.0.1:51820,10.0.0.10:51820,10.0.0.11:51820", "Comma-separated server endpoints")
	flag.Parse()

	logger := log.New(os.Stdout, "[server] ", log.LstdFlags|log.Lmicroseconds)

	mux := http.NewServeMux()

	// Minimal handshake endpoint (mock).
	mux.HandleFunc("/pqc/handshake", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		kem := pqc.NewMockKEM("kyber768")
		secret, err := kem.ServerRespond(ctx)
		if err != nil {
			http.Error(w, "handshake failed", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(secret)
	})

	// Management API: servers list (very simple).
	mux.HandleFunc("/api/servers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		endpoints := strings.Split(*serversCSV, ",")
		sb := strings.Builder{}
		sb.WriteString(`{"servers":[`)
		for i, ep := range endpoints {
			sb.WriteString(`{"endpoint":"` + strings.TrimSpace(ep) + `"}`)
			if i < len(endpoints)-1 {
				sb.WriteString(",")
			}
		}
		sb.WriteString(`]}`)
		_, _ = w.Write([]byte(sb.String()))
	})

	// Management API: basic policies (stub).
	mux.HandleFunc("/api/policies", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"rules":[{"if":"network==public-wifi","then":"protocol=stealth"}]}`))
	})

	srv := &http.Server{
		Addr:              *listen,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Printf("Server listening on %s", *listen)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	logger.Println("Shutting down server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
