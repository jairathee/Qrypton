//go:build windows

package tunnel

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type WireGuardWindows struct {
	logger *log.Logger
}

func NewWireGuard(logger *log.Logger) Manager {
	return &WireGuardWindows{logger: logger}
}

func (w *WireGuardWindows) Up(ctx context.Context, cfg Config) error {
	confPath, err := w.writeConfig(cfg)
	if err != nil {
		return err
	}
	exe := resolveWGExe()
	w.logger.Printf("WireGuard(up)[windows]: installing service from %s via %s", confPath, exe)
	cmd := exec.CommandContext(ctx, exe, "/installtunnelservice", confPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("wireguard install failed: %v: %s", err, string(out))
	}
	return nil
}

func (w *WireGuardWindows) Handover(ctx context.Context, ifName string, newEndpoint string) error {
	// For Windows service-based tunnels, update config then reinstall.
	appData := os.Getenv("LOCALAPPDATA")
	confPath := filepath.Join(appData, "Qrypton", "wgq0.conf")
	data, err := os.ReadFile(confPath)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "Endpoint =") {
			lines[i] = "Endpoint = " + newEndpoint
		}
	}
	if err := os.WriteFile(confPath, []byte(strings.Join(lines, "\n")), 0600); err != nil {
		return err
	}
	// Reinstall service to apply.
	exe := resolveWGExe()
	_ = exec.CommandContext(ctx, exe, "/uninstalltunnelservice", "wgq0").Run()
	cmd := exec.CommandContext(ctx, exe, "/installtunnelservice", confPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("wireguard reinstall failed: %v: %s", err, string(out))
	}
	return nil
}

func (w *WireGuardWindows) Down(ctx context.Context, ifName string) error {
	exe := resolveWGExe()
	cmd := exec.CommandContext(ctx, exe, "/uninstalltunnelservice", "wgq0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("wireguard uninstall failed: %v: %s", err, string(out))
	}
	return nil
}

func (w *WireGuardWindows) writeConfig(cfg Config) (string, error) {
	appData := os.Getenv("LOCALAPPDATA")
	dir := filepath.Join(appData, "Qrypton")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "wgq0.conf")

	privB64 := ""
	allowedIPs := "0.0.0.0/0, ::/0"
	if _, err := os.Stat(path); err == nil {
		if existing, err := os.ReadFile(path); err == nil {
			lines := strings.Split(string(existing), "\n")
			for _, line := range lines {
				trim := strings.TrimSpace(line)
				if strings.HasPrefix(trim, "PrivateKey") {
					parts := strings.SplitN(trim, "=", 2)
					if len(parts) == 2 {
						privB64 = strings.TrimSpace(parts[1])
					}
				}
				if strings.HasPrefix(trim, "AllowedIPs") {
					parts := strings.SplitN(trim, "=", 2)
					if len(parts) == 2 {
						if candidate := strings.TrimSpace(parts[1]); candidate != "" {
							allowedIPs = candidate
						}
					}
				}
			}
		}
	}
	if privB64 == "" {
		priv := make([]byte, 32)
		_, _ = rand.Read(priv)
		privB64 = base64.StdEncoding.EncodeToString(priv)
	}
	// Placeholder peer public key must be provided via env for real connectivity.
	peerPub := os.Getenv("QRYPTON_WG_PEER_PUB")
	if peerPub == "" {
		peerPub = "REPLACE_WITH_PEER_PUBLIC_KEY"
	}
	conf := fmt.Sprintf(`[Interface]
PrivateKey = %s
Address = 10.77.0.2/32
DNS = 1.1.1.1

[Peer]
PublicKey = %s
AllowedIPs = %s
Endpoint = %s
PersistentKeepalive = 25
`, privB64, peerPub, allowedIPs, cfg.PeerEndpoint)

	if err := os.WriteFile(path, []byte(conf), 0600); err != nil {
		return "", err
	}
	return path, nil
}

func resolveWGExe() string {
	// Default WireGuard install path; fallback to PATH.
	candidates := []string{
		`C:\Program Files\WireGuard\wireguard.exe`,
		`C:\Program Files (x86)\WireGuard\wireguard.exe`,
		"wireguard.exe",
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return "wireguard.exe"
}
