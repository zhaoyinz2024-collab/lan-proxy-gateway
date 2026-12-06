# Windows 10 transparent gateway design for Epson CH-TW5700TX

## User scenario

- Host OS: Windows 10 x64.
- Upstream: the Windows PC is already connected to the home router over Wi-Fi and has an existing local HTTP or SOCKS5 proxy.
- Client: Epson CH-TW5700TX remains connected to the same home Wi-Fi.
- Goal: route the projector's internet traffic through the PC proxy without configuring each projector app.

This is a routed-gateway requirement, not merely a LAN HTTP proxy or a Windows system-proxy setting.

## Critical topology constraint

Being on the same Wi-Fi does not make the Windows PC the projector's gateway. In the default home-router topology, the projector sends packets directly to the router, bypassing the PC.

At least one of these network arrangements is required:

1. **Preferred for same-SSID operation: router-assisted routing.** Reserve a stable LAN address for the Windows PC and configure the router's DHCP default-gateway option for the projector (or a dedicated client VLAN/SSID) to point to the PC. The router must also have a return route for the projector subnet through the PC, or the PC must perform a carefully scoped NAT. Consumer routers often do not expose per-client gateway or static-route controls. Do not change the gateway for the entire household.
2. **Fallback: a separate Windows-hosted Wi-Fi network.** The projector joins the Windows Mobile Hotspot; the PC uses its upstream Wi-Fi connection. Validate the adapter/driver supports simultaneous upstream Wi-Fi client and hosted hotspot operation. Windows ICS may provide DHCP/NAT but does not automatically guarantee that all traffic is redirected into this application's upstream proxy.
3. **Not sufficient:** enabling a LAN HTTP/SOCKS listener on the PC while leaving the projector's default gateway pointed at the home router.

The application must detect and explain an unsupported topology instead of claiming transparent proxying is active.

## Traffic-processing architecture

A complete transparent gateway has distinct stages:

1. Client packet reaches the Windows PC (via a gateway/route arrangement above).
2. Windows forwarding/NAT and firewall policy allow the client subnet to reach the proxy engine.
3. TCP connections are redirected while retaining original destination address/port. The proxy engine dials the original destination through the configured upstream HTTP CONNECT or SOCKS5 proxy.
4. DNS requests from the projector are handled by a dedicated DNS path, with loop prevention and explicit upstream selection. DNS redirection must not accidentally redirect the gateway's own upstream DNS/proxy connections.
5. UDP is handled only when the selected upstream supports the required semantics (for example SOCKS5 UDP ASSOCIATE) and the relay implementation is present. Unsupported UDP must be reported, not silently sent direct.
6. IPv6 must either have an equivalent supported interception/forwarding path or be explicitly blocked for the projector to prevent IPv6 bypass. Do not claim full-device coverage while IPv6 can escape through the router.

## Windows implementation choices

- The existing Go platform facade can implement read-only adapter/default-route discovery, administrator checks, and service lifecycle using documented Windows APIs.
- Windows Filtering Platform (WFP) offers ALE connect redirection, but local connection redirection alone is not a complete routed-client gateway. For transit traffic, packet forwarding/interception and original-destination recovery must be designed together.
- A production WFP callout generally requires a kernel driver plus a user-mode controller/service. This is a separate driver/installer/signing/test deliverable, not a small Go-only change.
- Evaluate a maintained, signed packet-diversion driver dependency (for example, a WinDivert-based backend) as an alternative before committing to a custom WFP callout. Validate licensing, signing, Windows 10 build support, IPv6, UDP, and original-destination semantics first.
- Never disable Windows Defender Firewall globally. Apply narrowly scoped, tagged rules and remove only rules owned by this application.
- Capture prior IP forwarding, route, DNS, ICS, and firewall state before any privileged change; require confirmation and provide rollback.

## Projector acceptance tests

- Verify the projector receives the intended default gateway and DNS server.
- Verify TCP, UDP DNS, UDP application traffic, QUIC, and IPv6 independently; record which are proxied, blocked, or unsupported.
- Verify the public egress address for the projector differs from the home's direct egress and matches the configured proxy exit where applicable.
- Stop the local proxy: projector traffic must fail closed, not fall back to direct internet access.
- Restart the PC and gateway service; verify settings recover without duplicate routes/filters.
- Verify projector local-network discovery/casting separately. LAN discovery traffic must not be forced through an internet proxy.

## Current milestone decision

Implement and validate the Windows 10 baseline and router/topology diagnostics first. Do not enable a "full transparent gateway" command until a real packet-steering backend, DNS handling, UDP policy, IPv6 policy, and rollback tests are complete.
