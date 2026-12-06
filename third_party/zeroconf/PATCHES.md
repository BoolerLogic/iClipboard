Based on grandcat/zeroconf v1.0.0, MIT licensed (see LICENSE).

This local copy contains narrowly scoped fixes required by iClipboard:

- Normalize the hostname/domain once (avoid `.local.local.`).
- Respond to direct A/AAAA/ANY hostname queries, including case-insensitive names.
- Support legacy unicast DNS questions sent to the mDNS port.
- Use SetMulticastInterface on Windows, where outbound interface control messages are unsupported; propagate send errors.
- Set multicast and unicast hop limit / TTL to 255.
- Advertise only addresses belonging to the receiving/sending interface. Infer the incoming interface from the peer address when Windows does not supply ancillary data.

Upstream references:
https://github.com/grandcat/zeroconf/issues/74
https://github.com/grandcat/zeroconf/pull/110

Run the local regression tests with `go test -race github.com/grandcat/zeroconf` from the project root.
