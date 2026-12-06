# Projector Compatibility Checklist

A projector connecting to LAN Proxy Gateway is not a single compatibility feature. Network access, proxy support, streaming applications, and screen-casting protocols must be checked independently.

## Information needed for a real-device test

- Manufacturer and exact model:
- Firmware / operating-system version:
- Network connection: Wi-Fi, Ethernet, or both:
- Does its Wi-Fi network settings expose a manual HTTP proxy field?
- Does it support a PAC URL / automatic proxy configuration?
- Can its IP address, gateway, and DNS be configured manually?
- Intended use: browser, streaming app, app store, screen mirroring, DLNA, Chromecast, Miracast, AirPlay, or another workflow:

Do not share account passwords, Wi-Fi passwords, or proxy credentials in a public issue.

## Compatibility paths

1. **Manual HTTP proxy or PAC available** — use the LAN HTTP/PAC mode first. This is the least invasive path.
2. **No proxy setting, but gateway/DNS can be configured** — requires the transparent gateway milestone. Do not point the projector at the Windows host until that feature is implemented and tested.
3. **Projector must join a Windows-hosted Wi-Fi network** — requires the Mobile Hotspot/ICS milestone and a compatible Windows Wi-Fi adapter.
4. **Casting / mirroring** — test separately. Discovery protocols may use multicast/broadcast and media transport may use UDP; a successful web proxy test does not prove casting works.

## Test matrix

| Test | Result | Notes |
|---|---|---|
| Obtain DHCP address | Not tested | |
| Reach Windows gateway | Not tested | |
| Resolve DNS | Not tested | |
| Open a normal HTTPS website | Not tested | |
| Use the target streaming application | Not tested | |
| Keep local LAN services reachable | Not tested | |
| DLNA / Chromecast / AirPlay / Miracast | Not tested | |
| Reconnect after Windows sleep/wake | Not tested | |
| Recover cleanly after gateway shutdown | Not tested | |

Only mark a model as supported after recording its exact model, firmware, Windows build, and test results.
