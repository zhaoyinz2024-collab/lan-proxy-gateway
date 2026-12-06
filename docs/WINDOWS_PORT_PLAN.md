# Windows Port Plan

This document tracks the Windows host port of LAN Proxy Gateway. The goal is feature parity where Windows provides a safe, supportable primitive; any feature that cannot be implemented safely must be reported as unavailable rather than silently approximated.

## Current baseline

- The Go module targets Go 1.25.
- The platform facade is in `internal/platform`; Darwin and Linux implementations exist.
- `internal/firewall` currently has Darwin/Linux backends and an unsupported fallback.
- `internal/systemproxy` has a macOS implementation and a non-macOS unsupported fallback.
- `internal/hotspot` currently detects macOS Internet Sharing only.
- Transparent TCP original-destination recovery is implemented for Darwin/Linux; the fallback returns `ErrOrigDSTNotSupported`.
- `cmd/elevate_unix.go` only covers Darwin/Linux.
- The release workflow currently builds Darwin and Linux artifacts only.

## Windows target

- Supported host: Windows 11 x64 first; Windows 10 x64 compatibility will be tested.
- Runtime: Go daemon/CLI first; a native GUI/installer is a later milestone.
- Client devices: phones, TVs, consoles, and projectors on the same LAN or a Windows-hosted hotspot.
- Upstream proxy: reuse an existing local HTTP or SOCKS5 proxy. This project does not provide proxy nodes or subscriptions.

## Milestones

### W0 — Windows build and safe platform baseline

- Add Windows build-tagged platform selection and elevation handling.
- Make `GOOS=windows GOARCH=amd64 go build ./...` a required validation.
- Implement read-only network-interface/default-route discovery.
- Implement administrator detection and Windows service lifecycle with explicit install/uninstall.
- Add Windows system-proxy support with exact state capture and restore.
- Keep firewall interception, DNS mutation, and hotspot interception unavailable until their dedicated backends pass tests.

Acceptance:
- Windows amd64 build succeeds.
- CLI reports unsupported features explicitly.
- Service install/uninstall does not alter unrelated services.
- System proxy enable/disable restores the exact prior WinINET settings, including bypass list and PAC URL.

### W1 — LAN HTTP/PAC sharing

- Verify HTTP proxy listener binding and LAN access controls.
- Generate PAC configuration using the existing rule engine.
- Expose the PAC URL and a device setup guide.
- Restrict management API to loopback by default; require an explicit authenticated configuration for LAN access.

Acceptance:
- A second device on the LAN can use HTTP/PAC when configured.
- Disabling the feature restores the Windows proxy settings exactly.
- No default route, firewall profile, or DNS settings are changed.

### W2 — Transparent IPv4 gateway

- Design a Windows Filtering Platform (WFP) backend and original-destination recovery.
- Evaluate a signed, supportable driver dependency only if WFP alone cannot meet the design.
- Implement tagged, idempotent firewall/filter installation and removal.
- Preserve pre-existing firewall policy and support crash-safe rollback.
- Add DNS interception only after resolver behavior, loop prevention, and rollback are covered by tests.

Acceptance:
- TCP redirect and original-destination recovery work on supported Windows builds.
- Uninstall removes only this application's filters and restores prior forwarding/DNS state.
- UDP behavior is explicitly documented; do not claim arbitrary UDP proxy support.

### W3 — Windows Mobile Hotspot / ICS

- Detect Windows hosted network / Mobile Hotspot and Internet Connection Sharing state.
- Do not silently enable or reconfigure ICS. Require user confirmation and record original settings.
- Determine whether the selected Windows build and Wi-Fi adapter support the required sharing mode.
- Validate client DHCP, DNS, gateway, and proxy reachability.

Acceptance:
- A test client can join the Windows-hosted network and reach the gateway.
- Disabling the feature restores prior sharing configuration.
- Unsupported adapters and configurations produce actionable diagnostics.

### W4 — Projector and device interoperability

- Test the projector's Wi-Fi/Ethernet path, proxy settings, DNS behavior, and app-specific traffic.
- Test casting protocols separately from internet proxying.
- Record verified models/firmware; do not infer compatibility from generic Android/Linux labels.

### W5 — Installer, GUI, release

- Add a signed installer/uninstaller and rollback path.
- Add a Windows GUI only after daemon behavior and service lifecycle stabilize.
- Publish checksums and Windows release artifacts from CI.

## Safety requirements

- Never disable Windows Defender Firewall globally.
- Never overwrite the user's default route without an explicit, reversible action.
- Never replace DNS or proxy settings without first capturing the exact prior state.
- Never expose the management API to the LAN without authentication.
- Every privileged operation must explain the change and support rollback.
- Prefer documented Windows APIs (Win32, Service Control Manager, WFP, IP Helper, WinINET/WinHTTP as appropriate) over shelling out to undocumented commands.
- Keep IPv4/IPv6 and TCP/UDP support claims precise.

## Development workflow

All port work is on the `windows-port` branch. The `main` branch remains unchanged until the port has repeatable Windows CI and hardware validation.
