# Table 4.1 – Adaptive Decision Rules Matrix

## (To be placed in Chapter 4.2 or 4.3)

| Rule ID | Context Input (Condition) | Threshold / Trigger | Action (Output) | Logic / Reasoning |
|---------|---------------------------|---------------------|-----------------|-------------------|
| **R1** | Application Detection | Process name contains "netflix", "nflx", "youtube", "chrome", "spotify", "utorrent", "qbittorrent", "steam", or "epic" | Switch Server → `stream.example:51820` (when Netflix detected) | High-bandwidth applications (especially streaming) benefit from optimized server endpoints. Netflix detection triggers server endpoint change to a hypothetical streaming-optimized server. Other applications (YouTube via Chrome, Spotify, torrent, gaming) are detected but currently use default routing. |
| **R2** | Firewall Detection | Network type is "wifi" AND firewall heuristics indicate restrictions (Windows Firewall enabled, UDP connectivity test to DNS fails, or corporate proxy detected) | Switch Protocol → `stealth` | Restrictive firewalls on WiFi networks (e.g., public hotspots, corporate networks) may block standard WireGuard UDP traffic. Protocol switching to "stealth" mode (currently a placeholder) is intended to bypass firewall restrictions. Firewall detection uses multi-heuristic approach: Windows Firewall status check (`netsh advfirewall`), UDP connectivity test to DNS servers (8.8.8.8:53, 1.1.1.1:53), and corporate proxy detection (`netsh winhttp show proxy`). |
| **R3** | Packet Loss | Packet loss > 0% measured via ICMP ping (10 packets to 8.8.8.8) | *No action currently implemented* | Packet loss is measured using the formula `(Sent - Received) / Sent * 100` via ICMP ping to Google DNS (8.8.8.8) with 10 packets. However, Forward Error Correction (FEC) is not yet implemented in the current codebase. This metric is collected for monitoring purposes and future enhancement. |
| **R4** | High Latency | Latency change > 25ms triggers re-evaluation (measured to 1.1.1.1) | *No server roaming implemented* | Latency is measured via ICMP ping (4 packets) to Cloudflare DNS (1.1.1.1) with average RTT extraction. The system detects significant latency changes (>25ms difference) to trigger re-evaluation, but geographic server selection or automatic server roaming based on latency thresholds is not yet implemented. The default server endpoint is hardcoded to an example address `203.0.113.10:51820` (documentation-only IP). |
| **R5** | Default | No specific triggers match above rules | Default Connect → Protocol: `wireguard`, Server: `203.0.113.10:51820`, SplitTunnel: `false` | Standard behavior when no adaptive rules apply. The system defaults to WireGuard protocol with a hardcoded example endpoint (documentation-only IP). Split tunneling is disabled by default. This provides a baseline connection configuration for standard network conditions. |

## Implementation Details

### Context Sensing Methods

**Application Detection (R1)**
- **Windows**: Uses `netstat -ano` for active connections and `tasklist` for running processes
- **Linux**: Uses `ss -tnp` for socket statistics
- **Detection**: String-based pattern matching against process names
- **Location**: `internal/adaptive/sensors.go::DetectActiveApp()`

**Firewall Detection (R2)**
- **Method**: Multi-heuristic approach
- **Heuristics**:
  1. Windows Firewall status check via `netsh advfirewall show allprofiles state`
  2. UDP connectivity test to DNS servers (8.8.8.8:53, 1.1.1.1:53) with 2-second timeout
  3. Corporate proxy detection via `netsh winhttp show proxy`
- **Location**: `internal/adaptive/sensors.go::DetectFirewall()`

**Packet Loss Measurement (R3)**
- **Method**: ICMP ping with packet counting
- **Formula**: `(Sent - Received) / Sent * 100`
- **Sample Size**: 10 packets (configurable)
- **Target**: 8.8.8.8 (Google DNS)
- **Location**: `internal/adaptive/sensors.go::MeasurePacketLoss()`

**Latency Measurement (R4)**
- **Method**: ICMP ping with RTT extraction
- **Windows**: `ping -n 4 <target>` with average RTT parsing
- **Linux**: `ping -c 4 <target>` with RTT statistics parsing
- **Target**: 1.1.1.1 (Cloudflare DNS)
- **Location**: `internal/adaptive/sensors.go::MeasureLatency()`

### Decision Engine

**Rule Evaluation Order**
1. Default decision is initialized (R5)
2. Firewall rule is evaluated (R2) - modifies protocol if conditions met
3. Application rule is evaluated (R1) - modifies server endpoint if Netflix detected
4. Final decision is returned

**Change Detection**
- Re-evaluation is triggered when:
  - Network type changes
  - Latency changes by > 25ms
  - Firewall status changes
- **Location**: `internal/adaptive/engine.go::HasSignificantChange()`

### Current Limitations

1. **FEC (R3)**: Forward Error Correction is not implemented despite packet loss measurement
2. **Server Roaming (R4)**: Geographic server selection and automatic server switching based on latency are not implemented
3. **Stealth Protocol (R2)**: Protocol switching to "stealth" is a placeholder; actual obfuscation techniques are not implemented
4. **Streaming Server (R1)**: Server endpoint change for Netflix uses a placeholder endpoint (`stream.example:51820`)
5. **Server Selection (R5)**: Default server is hardcoded; no dynamic server selection based on ping latency

### Future Enhancements

- Implementation of FEC for high packet loss scenarios
- Geographic server selection and automatic roaming based on latency thresholds
- Real stealth protocol implementation (Shadowsocks, obfs4, etc.)
- Dynamic server selection from a server pool based on ping latency
- Integration of packet loss thresholds for FEC activation


