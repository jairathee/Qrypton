//go:build linux

package adaptive

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"time"
)

// LinuxSensor implements platform-specific sensing for Linux.
type LinuxSensor struct{}

func NewSensor() Sensor {
	return &LinuxSensor{}
}

func (l *LinuxSensor) DetectNetworkType(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, "ip", "link", "show")
	out, err := cmd.Output()
	if err != nil {
		return "unknown", nil
	}
	
	output := strings.ToLower(string(out))
	if strings.Contains(output, "wlan") || strings.Contains(output, "wifi") {
		return "wifi", nil
	}
	if strings.Contains(output, "eth") || strings.Contains(output, "enp") {
		return "ethernet", nil
	}
	return "ethernet", nil
}

func (l *LinuxSensor) MeasureLatency(ctx context.Context, target string) (int, error) {
	cmd := exec.CommandContext(ctx, "ping", "-c", "4", target)
	out, err := cmd.Output()
	if err != nil {
		return 0, err
	}
	
	output := string(out)
	// Parse: "rtt min/avg/max/mdev = 10.234/25.567/30.123/5.234 ms"
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "rtt") || strings.Contains(line, "avg") {
			var min, avg, max, mdev float64
			if _, err := fmt.Sscanf(line, "%*s %f/%f/%f/%f", &min, &avg, &max, &mdev); err == nil {
				return int(avg), nil
			}
		}
	}
	return 50, nil
}

func (l *LinuxSensor) MeasurePacketLoss(ctx context.Context, target string, count int) (float64, error) {
	cmd := exec.CommandContext(ctx, "ping", "-c", fmt.Sprintf("%d", count), target)
	out, err := cmd.Output()
	if err != nil {
		return 0.0, err
	}
	
	output := string(out)
	// Parse: "4 packets transmitted, 4 received, 0% packet loss"
	var sent, received int
	var pct float64
	if _, err := fmt.Sscanf(output, "%d packets transmitted, %d received", &sent, &received); err == nil {
		if sent > 0 {
			return float64(sent-received) / float64(sent) * 100.0, nil
		}
	}
	if _, err := fmt.Sscanf(output, "%*s %f%% packet loss", &pct); err == nil {
		return pct, nil
	}
	return 0.0, nil
}

func (l *LinuxSensor) DetectActiveApp(ctx context.Context) (string, error) {
	// Use netstat or ss to detect active connections
	cmd := exec.CommandContext(ctx, "ss", "-tnp")
	out, err := cmd.Output()
	if err != nil {
		return "default", nil
	}
	
	output := strings.ToLower(string(out))
	if strings.Contains(output, ":443") || strings.Contains(output, ":80") {
		// Could parse process names from ss output
		return "streaming", nil
	}
	return "default", nil
}

func (l *LinuxSensor) DetectFirewall(ctx context.Context) (bool, error) {
	// Check iptables rules
	cmd := exec.CommandContext(ctx, "iptables", "-L", "-n")
	out, err := cmd.Output()
	if err == nil {
		output := string(out)
		if strings.Contains(output, "DROP") || strings.Contains(output, "REJECT") {
			// Firewall rules present
		}
	}
	
	// Test connectivity
	testTargets := []string{"8.8.8.8:53", "1.1.1.1:53"}
	for _, target := range testTargets {
		conn, err := net.DialTimeout("udp", target, 2*time.Second)
		if err != nil {
			return true, nil
		}
		conn.Close()
	}
	return false, nil
}

