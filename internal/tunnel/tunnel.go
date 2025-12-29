package tunnel

import "context"

// Config captures the minimal parameters needed to bring up a tunnel.
type Config struct {
	InterfaceName string
	PeerEndpoint  string
	SharedSecret  []byte
}

// Manager abstracts tunnel lifecycle operations.
type Manager interface {
	Up(ctx context.Context, cfg Config) error
	Handover(ctx context.Context, ifName string, newEndpoint string) error
	Down(ctx context.Context, ifName string) error
}

// Linux stub impl lives in linux_wireguard.go (build-tagged).
// Windows impl lives in win_wireguard.go (build-tagged).


