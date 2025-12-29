//go:build windows

package adaptive

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"time"
)

// Sensor interface for platform-specific context sensing.
type Sensor interface {
	DetectNetworkType(ctx context.Context) (string, error)
	MeasureLatency(ctx context.Context, target string) (int, error)
	MeasurePacketLoss(ctx context.Context, target string, count int) (float64, error)
	DetectActiveApp(ctx context.Context) (string, error)
	DetectFirewall(ctx context.Context) (bool, error)
}

// WindowsSensor implements platform-specific sensing for Windows.
type WindowsSensor struct{}

func NewSensor() Sensor {
	return &WindowsSensor{}
}

// DetectNetworkType identifies the primary network interface type.
func (w *WindowsSensor) DetectNetworkType(ctx context.Context) (string, error) {
	// Use PowerShell to query network adapters
	cmd := exec.CommandContext(ctx, "powershell", "-Command",
		"Get-NetAdapter | Where-Object {$_.Status -eq 'Up' -and $_.InterfaceDescription -notlike '*Virtual*' -and $_.InterfaceDescription -notlike '*TAP*' -and $_.InterfaceDescription -notlike '*WireGuard*'} | Select-Object -First 1 -ExpandProperty InterfaceDescription")

	out, err := cmd.Output()
	if err != nil {
		return "unknown", nil // Graceful fallback
	}

	desc := strings.ToLower(string(out))
	if strings.Contains(desc, "wireless") || strings.Contains(desc, "wi-fi") || strings.Contains(desc, "wifi") {
		return "wifi", nil
	}
	if strings.Contains(desc, "ethernet") || strings.Contains(desc, "lan") {
		return "ethernet", nil
	}
	if strings.Contains(desc, "cellular") || strings.Contains(desc, "wwan") {
		return "cellular", nil
	}
	return "ethernet", nil // Default assumption
}

// MeasureLatency performs ICMP ping to measure round-trip time.
func (w *WindowsSensor) MeasureLatency(ctx context.Context, target string) (int, error) {
	// Use ping with 4 packets, extract average RTT
	cmd := exec.CommandContext(ctx, "ping", "-n", "4", target)
	out, err := cmd.Output()
	if err != nil {
		return 0, err
	}

	// Parse output: "Average = 25ms"
	output := string(out)
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(strings.ToLower(line), "average") {
			// Extract number before "ms"
			parts := strings.Fields(line)
			for i, part := range parts {
				if strings.Contains(part, "ms") {
					var ms int
					fmt.Sscanf(part, "%dms", &ms)
					return ms, nil
				}
				// Sometimes it's "Average = 25ms" format
				if i > 0 && strings.Contains(part, "ms") {
					var ms int
					fmt.Sscanf(part, "%dms", &ms)
					return ms, nil
				}
			}
		}
	}

	// Fallback: try to extract any time value
	for _, line := range lines {
		if strings.Contains(line, "time") || strings.Contains(line, "ms") {
			var ms int
			if _, err := fmt.Sscanf(line, "%*s %*s %dms", &ms); err == nil {
				return ms, nil
			}
		}
	}

	return 50, nil // Default fallback latency
}

// MeasurePacketLoss calculates packet loss percentage via ping.
func (w *WindowsSensor) MeasurePacketLoss(ctx context.Context, target string, count int) (float64, error) {
	cmd := exec.CommandContext(ctx, "ping", "-n", fmt.Sprintf("%d", count), target)
	out, err := cmd.Output()
	if err != nil {
		return 0.0, err
	}

	output := string(out)
	// Parse: "Packets: Sent = 10, Received = 9, Lost = 1 (10% loss)"
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(strings.ToLower(line), "lost") {
			// Extract percentage
			var sent, received, lost int
			var pct float64
			if _, err := fmt.Sscanf(line, "%*s Sent = %d, Received = %d, Lost = %d", &sent, &received, &lost); err == nil {
				if sent > 0 {
					return float64(lost) / float64(sent) * 100.0, nil
				}
			}
			// Try percentage format
			if _, err := fmt.Sscanf(line, "%*s (%f%% loss)", &pct); err == nil {
				return pct, nil
			}
		}
	}

	return 0.0, nil // Assume no loss if parsing fails
}

// DetectActiveApp identifies high-bandwidth applications.
func (w *WindowsSensor) DetectActiveApp(ctx context.Context) (string, error) {
	// Query active network connections to identify apps
	cmd := exec.CommandContext(ctx, "netstat", "-ano")
	out, err := cmd.Output()
	if err != nil {
		return "default", nil
	}

	output := string(out)
	// Check for common streaming/torrent ports
	if strings.Contains(output, ":443") || strings.Contains(output, ":80") {
		// Check process names
		cmd2 := exec.CommandContext(ctx, "tasklist", "/FI", "STATUS eq RUNNING", "/FO", "CSV")
		out2, err := cmd2.Output()
		if err == nil {
			procList := string(out2)
			procListLower := strings.ToLower(procList)

			// Detect common apps
			if strings.Contains(procListLower, "netflix") || strings.Contains(procListLower, "nflx") {
				return "netflix", nil
			}
			if strings.Contains(procListLower, "spotify") {
				return "spotify", nil
			}
			if strings.Contains(procListLower, "youtube") || strings.Contains(procListLower, "chrome") {
				return "streaming", nil
			}
			if strings.Contains(procListLower, "utorrent") || strings.Contains(procListLower, "qbittorrent") || strings.Contains(procListLower, "transmission") {
				return "torrent", nil
			}
			if strings.Contains(procListLower, "steam") || strings.Contains(procListLower, "epic") {
				return "gaming", nil
			}
		}
	}

	return "default", nil
}

// DetectFirewall uses heuristics to detect restrictive firewalls/DPI.
func (w *WindowsSensor) DetectFirewall(ctx context.Context) (bool, error) {
	// Heuristic 1: Check if Windows Firewall is enabled
	cmd := exec.CommandContext(ctx, "netsh", "advfirewall", "show", "allprofiles", "state")
	out, err := cmd.Output()
	if err == nil {
		output := strings.ToLower(string(out))
		if strings.Contains(output, "on") {
			// Firewall is enabled, but that's normal
			// We need to test if it's blocking VPN protocols
		}
	}

	// Heuristic 2: Try to connect to common blocked ports
	// If we can't reach common VPN ports, likely firewall interference
	testTargets := []string{"8.8.8.8:53", "1.1.1.1:53"}
	for _, target := range testTargets {
		conn, err := net.DialTimeout("udp", target, 2*time.Second)
		if err != nil {
			// Can't reach DNS, might be firewall blocking
			return true, nil
		}
		conn.Close()
	}

	// Heuristic 3: Check for corporate proxy indicators
	cmd2 := exec.CommandContext(ctx, "netsh", "winhttp", "show", "proxy")
	out2, err := cmd2.Output()
	if err == nil {
		output := strings.ToLower(string(out2))
		if strings.Contains(output, "proxy") && !strings.Contains(output, "direct") {
			return true, nil // Proxy detected, likely restrictive
		}
	}

	return false, nil
}
