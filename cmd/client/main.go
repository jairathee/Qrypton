package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"qrypton/internal/adaptive"
	"qrypton/internal/pqc"
	"qrypton/internal/tunnel"
	"qrypton/internal/ui"
	"qrypton/pkg/config"
)

func main() {
	serverURL := flag.String("server", "http://127.0.0.1:8443", "Management server URL")
	webUI := flag.String("ui", "127.0.0.1:3000", "Local web UI listen address")
	ifName := flag.String("if", "wgq0", "Tunnel interface name")
	uiOnly := flag.Bool("ui-only", false, "Run adaptive engine + UI without bringing up the tunnel")
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	logger := log.New(os.Stdout, "[client] ", log.LstdFlags|log.Lmicroseconds)

	// Load default config (could be extended to read from file/env).
	cfg := config.ClientConfig{
		ServerURL:     *serverURL,
		PreferredKEM:  "kyber768",
		TunnelBackend: "wireguard",
	}

	// Initialize components (mock PQC, stub tunnel).
	kem := pqc.NewMockKEM(cfg.PreferredKEM)
	tun := tunnel.NewWireGuard(logger)
	engine := adaptive.NewEngine(logger)

	logger.Printf("Starting Adaptive Post-Quantum VPN client, server=%s", cfg.ServerURL)

	// Start local Web UI.
	state := ui.NewState()
	uiSrv := ui.NewServer(*webUI, state, logger)
	go func() {
		logger.Printf("Web UI listening on http://%s", *webUI)
		if err := uiSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Printf("ui error: %v", err)
		}
	}()
	defer func() { _ = uiSrv.Shutdown(context.Background()) }()

	// Sense → Decide → Connect loop (simplified).
	ctxInfo, err := engine.SenseContext(ctx)
	if err != nil {
		logger.Fatalf("context sensing failed: %v", err)
	}
	decision := engine.Decide(ctxInfo)
	logger.Printf("Decision: %+v", decision)
	state.SetDecision(decision)
	state.SetContext(ctxInfo)

	if *uiOnly {
		logger.Println("UI-only mode enabled: skipping PQC handshake and tunnel bring-up")
	} else {
		// Perform PQC handshake (mock).
		sharedSecret, err := kem.Handshake(ctx, cfg.ServerURL)
		if err != nil {
			logger.Fatalf("PQC handshake failed: %v", err)
		}
		logger.Printf("PQC shared secret established (%d bytes)", len(sharedSecret))

		// Bring up tunnel (stub).
		if err := tun.Up(ctx, tunnel.Config{
			InterfaceName: *ifName,
			PeerEndpoint:  decision.ServerEndpoint,
			SharedSecret:  sharedSecret,
		}); err != nil {
			logger.Fatalf("tunnel up failed: %v", err)
		}
		defer func() {
			_ = tun.Down(context.Background(), *ifName)
		}()

		logger.Println("Secure tunnel established. Monitoring for context changes...")
		state.SetConnected(true)
	}

	// Continuous monitor loop (simplified, periodic resense).
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Println("Shutting down client...")
			state.SetConnected(false)
			return
		case <-ticker.C:
			newCtxInfo, err := engine.SenseContext(ctx)
			if err != nil {
				logger.Printf("monitoring sense error: %v", err)
				continue
			}
			state.SetContext(newCtxInfo)
			if engine.HasSignificantChange(ctxInfo, newCtxInfo) {
				logger.Println("Context changed; re-evaluating...")
				ctxInfo = newCtxInfo
				newDecision := engine.Decide(ctxInfo)
				if !*uiOnly && newDecision.ServerEndpoint != decision.ServerEndpoint {
					logger.Printf("Handover to %s", newDecision.ServerEndpoint)
					if err := tun.Handover(ctx, *ifName, newDecision.ServerEndpoint); err != nil {
						logger.Printf("handover failed: %v", err)
					}
				}
				decision = newDecision
				state.SetDecision(decision)
			}
		}
	}
}
