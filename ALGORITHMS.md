# Algorithms Used in Qrypton

This document catalogs all cryptographic, networking, and decision-making algorithms implemented or referenced in the Qrypton Adaptive Post-Quantum VPN project.

## Post-Quantum Cryptography (PQC)

### Key Encapsulation Mechanism (KEM)

**CRYSTALS-Kyber-768** (Referenced, Currently Mocked)
- **Status**: Referenced in code but implemented as a mock placeholder
- **Location**: `internal/pqc/kem.go`, `cmd/client/main.go`, `cmd/server/main.go`
- **Purpose**: Quantum-resistant key exchange for establishing shared secrets
- **NIST Standard**: Selected as a PQC standard (NIST PQC Round 3, 2022)
- **Security Level**: Level 3 (equivalent to AES-192)
- **Key Sizes**: 
  - Public key: ~1,184 bytes
  - Secret key: ~2,400 bytes
  - Ciphertext: ~1,088 bytes
- **Current Implementation**: `MockKEM` generates 32 random bytes instead of performing actual Kyber operations
- **Future Integration**: Intended to use `liboqs` (Open Quantum Safe library) for real Kyber-768 operations

**Algorithm Details**:
- Based on structured lattices (module learning with errors, MLWE)
- Uses polynomial arithmetic in rings
- Provides IND-CCA2 security (indistinguishability under chosen-ciphertext attacks)

## WireGuard Tunnel Protocol

Qrypton uses WireGuard as the primary tunnel backend. WireGuard employs the following cryptographic algorithms:

### Key Exchange

**X25519 (Curve25519)**
- **Purpose**: Elliptic curve Diffie-Hellman (ECDH) key exchange
- **Security**: 128-bit security level
- **Key Size**: 32 bytes (256 bits)
- **Implementation**: Handled by WireGuard kernel/userspace implementation
- **Location**: WireGuard protocol specification (not directly in Qrypton codebase)

### Symmetric Encryption & Authentication

**ChaCha20Poly1305**
- **Purpose**: Authenticated encryption with associated data (AEAD)
- **Components**:
  - **ChaCha20**: Stream cipher for encryption (256-bit key, 96-bit nonce, 32-bit counter)
  - **Poly1305**: One-time authentication tag (MAC)
- **Security**: 128-bit security level
- **Key Size**: 32 bytes
- **Nonce Size**: 12 bytes
- **Tag Size**: 16 bytes
- **Implementation**: Provided by WireGuard implementation

### Hash Function

**BLAKE2s**
- **Purpose**: Cryptographic hash function for key derivation and message authentication
- **Output Size**: 256 bits (32 bytes)
- **Security**: 128-bit security level
- **Implementation**: Used internally by WireGuard for Noise protocol operations

### Protocol Framework

**Noise Protocol Framework**
- **Purpose**: Handshake protocol for establishing secure channels
- **Pattern**: WireGuard uses `Noise_IKpsk2_25519_ChaChaPoly_BLAKE2s`
- **Phases**:
  1. **Handshake**: Establishes shared keys using X25519
  2. **Transport**: Encrypts data using ChaCha20Poly1305 with derived keys
- **Implementation**: Handled by WireGuard kernel/userspace code

## Adaptive Decision Engine

### Context Sensing Algorithms

**Network Type Detection**
- **Method**: Platform-specific interface enumeration
- **Windows**: PowerShell `Get-NetAdapter` query with pattern matching
- **Linux**: `ip link show` command parsing
- **Classification**: Heuristic-based string matching (wifi/ethernet/cellular/unknown)
- **Location**: `internal/adaptive/sensors.go`, `internal/adaptive/sensors_linux.go`

**Latency Measurement**
- **Method**: ICMP ping (Internet Control Message Protocol)
- **Windows**: `ping -n 4 <target>` with output parsing
- **Linux**: `ping -c 4 <target>` with RTT extraction
- **Target**: Defaults to `1.1.1.1` (Cloudflare DNS)
- **Output**: Average round-trip time (RTT) in milliseconds
- **Algorithm**: Statistical averaging of multiple ping samples
- **Location**: `internal/adaptive/sensors.go`

**Packet Loss Calculation**
- **Method**: ICMP ping with packet counting
- **Formula**: `(Sent - Received) / Sent * 100`
- **Sample Size**: 10 packets (configurable)
- **Target**: Defaults to `8.8.8.8` (Google DNS)
- **Location**: `internal/adaptive/sensors.go`

**Active Application Detection**
- **Method**: Process enumeration and network connection analysis
- **Windows**: 
  - `netstat -ano` for active connections
  - `tasklist` for running processes
  - Pattern matching against known application names
- **Linux**: `ss -tnp` for socket statistics
- **Detection Patterns**:
  - Netflix: Process name contains "netflix" or "nflx"
  - Spotify: Process name contains "spotify"
  - Streaming: Chrome/YouTube processes with port 443/80
  - Torrent: uTorrent, qBittorrent, Transmission
  - Gaming: Steam, Epic Games Launcher
- **Classification**: String-based heuristic matching
- **Location**: `internal/adaptive/sensors.go`

**Firewall Detection**
- **Method**: Multi-heuristic approach
- **Heuristics**:
  1. Windows Firewall status check (`netsh advfirewall`)
  2. UDP connectivity test to DNS servers (8.8.8.8:53, 1.1.1.1:53)
  3. Corporate proxy detection (`netsh winhttp show proxy`)
- **Decision Logic**: Returns `true` if any restrictive indicator is found
- **Location**: `internal/adaptive/sensors.go`

### Decision-Making Algorithm

**Rule-Based Decision Engine**
- **Type**: Deterministic rule evaluation
- **Input**: `ContextInfo` (network type, latency, packet loss, active app, firewall status)
- **Output**: `Decision` (protocol, server endpoint, split tunnel flag)
- **Rules**:
  1. **Default**: Protocol = "wireguard", Server = hardcoded endpoint, SplitTunnel = false
  2. **Firewall Rule**: IF `networkType == "wifi" AND firewall == true` THEN `protocol = "stealth"`
  3. **Streaming Rule**: IF `activeApp == "netflix"` THEN `serverEndpoint = "stream.example:51820"`
- **Location**: `internal/adaptive/engine.go::Decide()`

**Change Detection Algorithm**
- **Purpose**: Determine when context changes significantly enough to trigger re-evaluation
- **Method**: Threshold-based comparison
- **Thresholds**:
  - Network type change: Any difference triggers re-evaluation
  - Latency change: > 25ms difference triggers re-evaluation
  - Firewall status change: Any difference triggers re-evaluation
- **Formula**: `abs(prev.LatencyMs - curr.LatencyMs) > 25`
- **Location**: `internal/adaptive/engine.go::HasSignificantChange()`

## Random Number Generation

**crypto/rand (Go Standard Library)**
- **Purpose**: Cryptographically secure random number generation
- **Usage**: 
  - PQC mock secret generation (`internal/pqc/kem.go`)
  - WireGuard private key generation (`internal/tunnel/win_wireguard.go`)
- **Implementation**: Platform-specific CSPRNG (Cryptographically Secure Pseudorandom Number Generator)
- **Windows**: Uses `CryptGenRandom` API
- **Linux**: Uses `/dev/urandom`

## Encoding/Serialization

**Base64 Encoding**
- **Purpose**: Encoding binary keys for WireGuard configuration files
- **Standard**: RFC 4648 Base64 encoding
- **Usage**: WireGuard private/public key encoding
- **Location**: `internal/tunnel/win_wireguard.go`

**JSON Encoding**
- **Purpose**: API response serialization
- **Usage**: 
  - `/api/status` endpoint responses
  - Server list endpoints
  - Policy rules
- **Location**: `internal/ui/ui.go`, `cmd/server/main.go`

## Network Protocols

**HTTP/1.1**
- **Purpose**: Management API communication
- **Usage**: PQC handshake endpoint (`/pqc/handshake`), status API (`/api/status`)
- **Location**: `cmd/server/main.go`, `internal/pqc/kem.go`

**UDP (User Datagram Protocol)**
- **Purpose**: WireGuard tunnel transport
- **Port**: 51820 (default WireGuard port)
- **Usage**: All tunneled traffic

**ICMP (Internet Control Message Protocol)**
- **Purpose**: Latency and packet loss measurement
- **Type**: Echo Request/Reply (ping)
- **Usage**: Context sensing for adaptive engine

## Summary Table

| Algorithm Category | Algorithm Name | Status | Security Level | Location |
|-------------------|----------------|--------|----------------|----------|
| PQC KEM | CRYSTALS-Kyber-768 | Mocked | Level 3 (AES-192 equiv) | `internal/pqc/` |
| Key Exchange | X25519 (Curve25519) | Active (via WireGuard) | 128-bit | WireGuard impl |
| Symmetric Encryption | ChaCha20 | Active (via WireGuard) | 128-bit | WireGuard impl |
| Authentication | Poly1305 | Active (via WireGuard) | 128-bit | WireGuard impl |
| Hash Function | BLAKE2s | Active (via WireGuard) | 128-bit | WireGuard impl |
| Protocol Framework | Noise Protocol | Active (via WireGuard) | 128-bit | WireGuard impl |
| Random Generation | crypto/rand | Active | Platform CSPRNG | Go stdlib |
| Encoding | Base64 | Active | N/A | Go stdlib |
| Encoding | JSON | Active | N/A | Go stdlib |
| Network Protocol | HTTP/1.1 | Active | N/A | Go stdlib |
| Network Protocol | UDP | Active | N/A | OS |
| Network Protocol | ICMP | Active | N/A | OS |
| Decision Engine | Rule-based evaluation | Active | N/A | `internal/adaptive/` |
| Context Sensing | Heuristic pattern matching | Active | N/A | `internal/adaptive/sensors*.go` |

## Future Algorithm Integrations

1. **Real PQC Implementation**: Integration of `liboqs` for actual Kyber-768 operations
2. **Additional PQC Algorithms**: Potential support for Dilithium (digital signatures)
3. **Stealth Protocol**: Implementation of obfuscation techniques (Shadowsocks, obfs4, etc.)
4. **Machine Learning**: Potential ML-based decision engine for adaptive routing
5. **Advanced Context Sensing**: eBPF-based network monitoring (Linux), Windows ETW (Event Tracing for Windows)

## References

- **CRYSTALS-Kyber**: https://pq-crystals.org/kyber/
- **WireGuard Protocol**: https://www.wireguard.com/protocol/
- **Noise Protocol Framework**: https://noiseprotocol.org/
- **NIST PQC Standards**: https://csrc.nist.gov/projects/post-quantum-cryptography
- **Open Quantum Safe (liboqs)**: https://openquantumsafe.org/


