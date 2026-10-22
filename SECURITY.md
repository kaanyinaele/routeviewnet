# Security Policy

RouteViewNet is a local network monitor that runs with elevated capabilities
and serves a dashboard with an unauthenticated, unencrypted local API. This
document covers how to report vulnerabilities and what the known security
boundaries of the current release are.

## Reporting a vulnerability

Please report privately through
[GitHub Security Advisories](https://github.com/kaanyinaele/routeviewnet/security/advisories/new).

Do not open a public issue for anything that can be exploited before a user
has updated. If a report is not exploitable, it may be discussed publicly, and
the reporter will be redirected to an issue.

Reports are acknowledged within a week and fixed in the next release, or in a
patch release if the issue is severe.

## Supported versions

| Version | Supported |
|---------|-----------|
| 1.0.x   | Yes       |

Run `routeviewnetd --version`, or check the version reported at
`http://localhost:4545/api/v1/health`, to see what you are running.

## Known limitations in v1 (design decisions, not bugs)

These are load-bearing boundaries of the current release. They are listed here
so that a user with a different threat model can make an informed choice — do
not report them as vulnerabilities; changing them is roadmap work tracked in
the repository.

- **No authentication on the API and dashboard.** Everything at
  `http://localhost:4545` is open to whatever can reach the listener. The
  default configuration binds to `127.0.0.1`, where only local processes can
  connect; setting `server.host: "0.0.0.0"` makes the dashboard and API
  reachable by other machines on the network, and the daemon logs a warning
  each time it starts in that mode.

- **API writes are restricted to the local machine; reads are not.** Because
  there is no authentication, the browser's ambient authority is the only
  thing driving the state-changing API when it runs locally. This is guarded
  by a CSRF filter (Content-Type must be application/json and Origin must be
  allowed), Host-header validation against DNS rebinding, a WebSocket Origin
  check, and a strict Content-Security-Policy. When the daemon is bound to
  `0.0.0.0`, LAN machines can read the dashboard and API but cannot change
  state: state-changing requests from non-loopback connections are refused
  unless `server.lan_write_access: true` opted in. These protections are
  against *browser-based* attacks on the local machine and LAN write abuse;
  a process running on the same machine faces none of them.

- **The daemon runs with CAP_DAC_READ_SEARCH when per-app traffic monitoring
  is enabled.** This capability bypasses every file-read permission check on
  the system while it is held — the daemon only uses it to read
  `/proc/[pid]/fd`. The sandbox is an allow-list (empty tmpfs root plus
  read-only binds for `/etc`, `/proc`, `/sys` and the binaries), so nothing
  outside those trees exists in the unit's namespace, and the credential
  files inside `/etc` are named inaccessible; the capability itself is
  still broad. `systemctl edit routeviewnetd` can drop it if you do not use
  the feature; see the comments in `packaging/systemd/routeviewnetd.service`.

- **The alert webhook sends host and alert data to a configured URL.** It is
  validated (http/https only, loopback and link-local blocked, redirects
  refused), but it is an outbound channel populated from the same
  configuration the API can change.
