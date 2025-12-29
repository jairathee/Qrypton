package adaptive

import (
	"context"
	"log"
	"time"
)

// ContextInfo represents sensed environment details.
type ContextInfo struct {
	NetworkType string  `json:"networkType"` // wifi|ethernet|cellular|unknown
	LatencyMs   int     `json:"latencyMs"`
	PacketLoss  float64 `json:"packetLoss"`
	ActiveApp   string  `json:"activeApp"` // demo: "netflix"|"torrent"|"default"
	Firewall    bool    `json:"firewall"`
}

// Decision encodes connection choices.
type Decision struct {
	Protocol       string `json:"protocol"` // "wireguard"|"stealth"
	ServerEndpoint string `json:"serverEndpoint"`
	SplitTunnel    bool   `json:"splitTunnel"`
}

type Engine struct {
	logger *log.Logger
	sensor Sensor
}

func NewEngine(logger *log.Logger) *Engine {
	return &Engine{
		logger: logger,
		sensor: NewSensor(),
	}
}

// SenseContext uses platform sensors to gather real environment data.
func (e *Engine) SenseContext(ctx context.Context) (ContextInfo, error) {
	ci := ContextInfo{}

	// Detect network type
	netType, err := e.sensor.DetectNetworkType(ctx)
	if err != nil {
		e.logger.Printf("network type detection failed: %v, using default", err)
		netType = "unknown"
	}
	ci.NetworkType = netType

	// Measure latency to a reliable target (Cloudflare DNS)
	latency, err := e.sensor.MeasureLatency(ctx, "1.1.1.1")
	if err != nil {
		e.logger.Printf("latency measurement failed: %v, using default", err)
		latency = 50 // Default fallback
	}
	ci.LatencyMs = latency

	// Measure packet loss
	loss, err := e.sensor.MeasurePacketLoss(ctx, "8.8.8.8", 10)
	if err != nil {
		e.logger.Printf("packet loss measurement failed: %v, using default", err)
		loss = 0.0
	}
	ci.PacketLoss = loss

	// Detect active application
	app, err := e.sensor.DetectActiveApp(ctx)
	if err != nil {
		e.logger.Printf("app detection failed: %v, using default", err)
		app = "default"
	}
	ci.ActiveApp = app

	// Detect firewall/restrictions
	firewall, err := e.sensor.DetectFirewall(ctx)
	if err != nil {
		e.logger.Printf("firewall detection failed: %v, assuming clear", err)
		firewall = false
	}
	ci.Firewall = firewall

	return ci, nil
}

// Decide applies simple rules per the spec.
func (e *Engine) Decide(ci ContextInfo) Decision {
	d := Decision{
		Protocol: "wireguard",
		// Default server endpoint uses a documentation-only example IP (RFC 5737).
		// Replace with your real WireGuard server before production use.
		ServerEndpoint: "203.0.113.10:51820",
		SplitTunnel:    false,
	}
	if ci.NetworkType == "wifi" && ci.Firewall {
		d.Protocol = "stealth"
	}
	if ci.ActiveApp == "netflix" {
		// Pick a hypothetical low-latency streaming server.
		d.ServerEndpoint = "stream.example:51820"
	}
	return d
}

// HasSignificantChange decides whether to re-evaluate.
func (e *Engine) HasSignificantChange(prev, curr ContextInfo) bool {
	if prev.NetworkType != curr.NetworkType {
		return true
	}
	if abs(prev.LatencyMs-curr.LatencyMs) > 25 {
		return true
	}
	if prev.Firewall != curr.Firewall {
		return true
	}
	return false
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// Backoff sleeps a small amount; placeholder for jittered timers.
func (e *Engine) Backoff() {
	time.Sleep(250 * time.Millisecond)
}
