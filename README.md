Adaptive Post-Quantum VPN (Qrypton)
===================================

Qrypton is an experimental, adaptive, post-quantum VPN prototype written in Go.  
It combines a mock post-quantum key exchange, a WireGuard-based tunnel backend, and an adaptive decision engine that senses network context and selects protocols/endpoints accordingly.

This repository is intended for research, experimentation, and educational use only.

### High-level goals

- **Post-quantum-ready handshake**: PQC-first key establishment using a pluggable KEM interface (mocked today, designed to integrate `liboqs` later).
- **WireGuard tunnel backend**: Abstracted tunnel manager, with a Windows implementation using the official WireGuard client and a Linux stub.
- **Adaptive decision engine**: Rule-based engine that reacts to context (latency, packet loss, firewall heuristics, active applications).
- **Web-based local UI**: Lightweight web UI for visualizing sensed context and decisions.

---

## Project layout

```text
cmd/
  client/          # CLI client entrypoint (adaptive engine + UI + tunnel control)
  server/          # Management / handshake server (mock PQC, server list, policies)
internal/
  adaptive/        # Adaptive Logic Engine (context sensing + rule-based decisions)
  pqc/             # PQC KEM interface and mock implementation
  tunnel/          # Tunnel manager abstraction (WireGuard Windows impl + Linux stub)
  ui/              # Local web UI HTTP server + static assets
pkg/
  config/          # Shared configuration types
docs/
  (conceptual docs live as top-level .md/.html files, e.g. ADAPTIVE_DECISION_RULES.md, ALGORITHMS.md)
```

Key conceptual documents:

- `ADAPTIVE_DECISION_RULES.md`: Design of the adaptive rules and sensing heuristics.
- `ALGORITHMS.md`: Cryptography, networking, and decision algorithms used or referenced.
- `reviewpaper.html`: Longer-form background / literature-style writeup.

---

## Components

### Client (`cmd/client`)

- Starts the adaptive engine and periodically senses:
  - Network type (wifi/ethernet/cellular/unknown).
  - Latency to a well-known DNS endpoint.
  - Packet loss to another well-known DNS endpoint.
  - Basic firewall/proxy heuristics.
  - Active high-bandwidth applications (heuristic only).
- Runs a local web UI server bound to a configurable address (default `127.0.0.1:3000`).
- Performs a mock PQC handshake against the management server.
- Brings up a WireGuard-based tunnel via the tunnel manager abstraction, using the adaptive engine’s decision (`protocol`, `serverEndpoint`, `splitTunnel`).

### Server (`cmd/server`)

- Exposes a minimal HTTP API:
  - `/pqc/handshake`: Mock PQC handshake that returns random shared secret bytes.
  - `/api/servers`: Returns a JSON list of candidate WireGuard endpoints.
  - `/api/policies`: Returns stubbed policy rules for the adaptive logic (currently static).
- Is intended to run in a controlled lab/dev environment, not open to the public Internet without hardening.

### Adaptive Engine (`internal/adaptive`)

- `Sensor` interface with Windows and Linux-specific implementations (see `sensors.go`, `sensors_linux.go`).
- `Engine`:
  - `SenseContext`: Uses the sensor to build a `ContextInfo` struct.
  - `Decide`: Applies simple rules to choose protocol and server endpoint.
  - `HasSignificantChange`: Detects when context changes enough to warrant re-evaluation.
- Default behavior:
  - Protocol defaults to `wireguard`.
  - Server endpoint defaults to an example address `203.0.113.10:51820` (documentation-only IP, safe as a placeholder).

### Tunnel Manager (`internal/tunnel`)

- `Manager` interface with a Windows WireGuard implementation and a Linux stub:
  - **Windows**:
    - Writes `wgq0.conf` into `%LOCALAPPDATA%\Qrypton\`.
    - Uses `wireguard.exe /installtunnelservice` and `/uninstalltunnelservice` to manage the tunnel.
    - Private key is generated locally and stored in the config file.
    - Peer public key must be provided via the `QRYPTON_WG_PEER_PUB` environment variable or filled manually.
  - **Linux**:
    - Currently logs actions instead of configuring a real WireGuard interface (stub only).

### UI (`internal/ui`)

- Small HTTP server that serves a static HTML dashboard (`internal/ui/static/index.html`).
- Uses Tailwind CSS (loaded from a CDN) for styling.
- Displays sensed context and the latest adaptive decision.

---

## Build and run

### Prerequisites

- **Go**: Go 1.21+ (1.22 recommended).
- **Platform**:
  - Windows 10+ or a recent Linux distribution.
  - For Windows tunnel operation, install the official WireGuard client.
- **WireGuard (Windows)**:
  - Install WireGuard from the official site.
  - Ensure `wireguard.exe` is either in `C:\Program Files\WireGuard\` or on `PATH`.

### Clone and build

From the `Qrypton` directory:

```bash
go mod download
go build ./cmd/client
go build ./cmd/server
```

This produces `client` and `server` binaries (or `client.exe` / `server.exe` on Windows).

### Running the server (demo)

```bash
./server --listen :8443
```

- Binds an HTTP server on port `8443` (change via `--listen`).
- Serves mock PQC handshake and management APIs.

### Running the client (demo)

Basic local demo with management server on the same machine:

```bash
./client --server http://127.0.0.1:8443 --ui 127.0.0.1:3000
```

Flags:

- `--server`: Management server URL (default `http://127.0.0.1:8443`).
- `--ui`: Local UI listen address (default `127.0.0.1:3000`).
- `--if`: Tunnel interface name (default `wgq0`).
- `--ui-only`: If set, runs sensing + UI only, without performing PQC handshake or bringing up the tunnel.

On Windows, to actually bring up a WireGuard tunnel:

1. Install WireGuard for Windows.
2. Set the peer public key environment variable:

   ```powershell
   setx QRYPTON_WG_PEER_PUB "REPLACE_WITH_PEER_PUBLIC_KEY"
   ```

3. Start the demo client pointing at a real management server or lab endpoint.

The client will:

- Write `%LOCALAPPDATA%\Qrypton\wgq0.conf`.
- Call `wireguard.exe /installtunnelservice` to activate the tunnel.
- Call `wireguard.exe /uninstalltunnelservice wgq0` on shutdown.

---

## Security and privacy notes

- **Prototype only**:
  - The PQC handshake is a mock and does not perform real Kyber operations yet.
  - Authentication, authorization, and certificate lifecycle are minimal.
  - Linux tunnel management is stubbed and does not configure a real WireGuard interface.
- **Example endpoints only**:
  - Any non-localhost endpoints in the code or docs (such as `203.0.113.10:51820`) are documentation-only example addresses and are not tied to live infrastructure.
  - Replace them with your own test endpoints in controlled environments.
- **Do not use in production**:
  - This project has not undergone a formal security review or audit.
  - It is not hardened for hostile or Internet-scale environments.

Before publishing data or logs derived from Qrypton, review them carefully to ensure no private infrastructure details, credentials, or user-identifying information are included.

---

## Roadmap (short)

- Integrate `liboqs` for a real Kyber KEM (and optionally PQ signatures such as Dilithium).
- Implement full WireGuard setup via `wgctrl` / netlink on Linux.
- Expand adaptive rules and add telemetry-driven decision logic.
- Implement real stealth protocol modes (e.g., Shadowsocks, obfs4, or other obfuscation layers).
- Improve UI and observability (metrics, tracing, richer status views).

---

## Repository

The canonical GitHub repository for this prototype is:

- `https://github.com/jairathee/Qrypton`

Contributions, issue reports, and feedback are welcome, with the understanding that this is an experimental research codebase.

