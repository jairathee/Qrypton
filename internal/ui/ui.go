package ui

import (
	"context"
	"embed"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"sync"
	"time"

	"qrypton/internal/adaptive"
)

//go:embed static/*
var staticFS embed.FS

type State struct {
	mu        sync.RWMutex
	connected bool
	decision  adaptive.Decision
	context   adaptive.ContextInfo
}

func NewState() *State { return &State{} }

func (s *State) SetConnected(v bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.connected = v
}

func (s *State) SetDecision(d adaptive.Decision) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.decision = d
}

func (s *State) SetContext(ci adaptive.ContextInfo) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.context = ci
}

func (s *State) Snapshot() (bool, adaptive.Decision) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.connected, s.decision
}

func (s *State) SnapshotContext() adaptive.ContextInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.context
}

type UIServer struct {
	srv    *http.Server
	logger *log.Logger
}

func NewServer(addr string, state *State, logger *log.Logger) *UIServer {
	mux := http.NewServeMux()
	tmpl := template.Must(template.ParseFS(staticFS, "static/index.html"))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		connected, decision := state.Snapshot()
		ctxInfo := state.SnapshotContext()
		_ = tmpl.Execute(w, map[string]any{
			"Connected": connected,
			"Decision":  decision,
			"Context":   ctxInfo,
		})
	})

	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		connected, decision := state.Snapshot()
		ctxInfo := state.SnapshotContext()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"connected": connected,
			"decision":  decision,
			"context":   ctxInfo,
		})
	})

	// Static assets (css/js) could be added under static/ later.

	return &UIServer{
		srv: &http.Server{
			Addr:              addr,
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
		},
		logger: logger,
	}
}

func (u *UIServer) ListenAndServe() error              { return u.srv.ListenAndServe() }
func (u *UIServer) Shutdown(ctx context.Context) error { return u.srv.Shutdown(ctx) }
