//go:build linux

package tunnel

import (
	"context"
	"log"
)

// WireGuardLinux is a stub manager for Linux WireGuard.
type WireGuardLinux struct {
	logger *log.Logger
}

func NewWireGuard(logger *log.Logger) Manager {
	return &WireGuardLinux{logger: logger}
}

func (w *WireGuardLinux) Up(ctx context.Context, cfg Config) error {
	w.logger.Printf("WireGuard(up)[linux]: if=%s endpoint=%s secretLen=%d", cfg.InterfaceName, cfg.PeerEndpoint, len(cfg.SharedSecret))
	return nil
}

func (w *WireGuardLinux) Handover(ctx context.Context, ifName string, newEndpoint string) error {
	w.logger.Printf("WireGuard(handover)[linux]: if=%s newEndpoint=%s", ifName, newEndpoint)
	return nil
}

func (w *WireGuardLinux) Down(ctx context.Context, ifName string) error {
	w.logger.Printf("WireGuard(down)[linux]: if=%s", ifName)
	return nil
}



