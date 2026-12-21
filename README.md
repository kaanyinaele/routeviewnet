# RouteViewNet

**A local-first Linux network and memory health monitor that explains problems in plain English.**

[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-%E2%89%A51.25-00ADD8?logo=go&logoColor=white)](go.mod)
[![Node](https://img.shields.io/badge/Node-%E2%89%A520-339933?logo=node.js&logoColor=white)](web/package.json)
[![Platform](https://img.shields.io/badge/platform-Linux-lightgrey?logo=linux&logoColor=black)](#requirements)

RouteViewNet is a single Go daemon, a local SQLite database, and a web dashboard at
<http://localhost:4545>. It watches your network connection and system memory/load,
stores the history locally, and turns the data into plain-English health scores, alerts,
and troubleshooting guidance. No cloud, no account, no telemetry.

> **New to Linux or networking?** Start with the [User Guide](docs/user-guide.md).
> It explains every page of the app without jargon and is also installed to
> `/usr/share/doc/routeviewnet/user-guide.md`.

## Table of contents

- [Features](#features)
- [How it works](#how-it-works)
- [Requirements](#requirements)
- [Quick start](#quick-start)
- [Installation](#installation)
- [Usage](#usage)
- [Configuration](#configuration)
- [Security and privacy](#security-and-privacy)
- [HTTP API](#http-api)
- [Development](#development)
- [Packaging and releases](#packaging-and-releases)
- [Repository layout](#repository-layout)
- [Known limitations](#known-limitations)
- [Contributing](#contributing)
- [License](#license)

## Features

- **Network health**
  - Interface statistics and bandwidth rates, including primary-interface detection on
    multi-homed machines.
  - Per-app data usage from TCP byte counters attributed via socket inodes.
  - Gateway and internet reachability, packet loss, and latency checks.
  - DNS latency measured as a real A/AAAA round trip to the resolver in `/etc/resolv.conf`.
  - LAN device discovery from the IPv4 neighbor table (`ip neigh`), with nicknames and
    trusted-device labels.
- **Memory and load health**
  - RAM and swap usage, top memory consumers, load averages, and the daemon's own footprint.
- **Interpretation, not just charts**
  - Deterministic 0–100 health score.
  - Deduplicated, non-flapping alerts with debounce and resolve hysteresis.
  - Rule-based troubleshooting explanations, for example: *"Your gateway is fine; DNS is
    slow — check your resolver."*
- **Alert delivery**
  - Desktop notifications while the dashboard is open.
  - Outbound JSON webhook (`alerts.webhook_url`) for alerts when no dashboard is open.
- **Local-first and private by default**
  - Binds to `127.0.0.1` by default.
  - Stores history in a local SQLite database with configurable retention.
  - Does not store process command lines unless explicitly enabled.

## How it works

```text
collectors ──▶ storage (SQLite/WAL) ──▶ API (chi, /api/v1) ──▶ dashboard (embedded React)
     │                                        ▲
     └──▶ engines (alerts → health score → explanations) ──▶ event bus ──▶ WebSocket fan-out
```

- The **daemon** (`routeviewnetd`) runs collection loops, persists observations, evaluates
  alert rules, computes the health score, serves the API/WebSocket, and serves the embedded
  dashboard.
- The **desktop app** (`routeviewnet-gui`) is a small GTK3/WebKitGTK window onto the same
  dashboard. Closing it does not stop the daemon or collection.
- The **dashboard** is a Vite + React + TypeScript + Tailwind + Recharts app embedded into
  the Go binary at build time.

See [docs/architecture.md](docs/architecture.md) for the full design.

## Requirements

| Component | Requirement |
|---|---|
| OS | Linux (collectors read `/proc`, `/sys`, and run `ip neigh`) |
| Go | ≥ 1.25 (see [`go.mod`](go.mod)) |
| Node.js | ≥ 20 for building the dashboard |
| Desktop app build | `libgtk-3-dev`, `libwebkit2gtk-4.1-dev` |
| Package install | Debian/Ubuntu amd64 |

Install the desktop build dependencies on Debian/Ubuntu:

```bash
sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev
```

The built desktop app needs only the runtime libraries; the `.deb` declares them as a
`Recommends`, so a headless server can install the daemon and browser dashboard with
`--no-install-recommends`.

## Quick start

### From source

```bash
make all        # build dashboard + daemon (with embedded dashboard) + desktop app
make test       # gofmt check + go vet + unit/integration tests
make run        # run with a local ./tmp config and debug logging
```

Then open <http://localhost:4545>.

For dashboard development with hot reload:

```bash
cd web && npm run dev   # serves on :3000 and proxies /api to :4545
```

Run `make run` in another terminal.

### Build and install the `.deb`

```bash
make deb
sudo dpkg -i routeviewnet_1.0.1_amd64.deb
```

### Install the latest release

One-line installer for Debian/Ubuntu amd64:

```bash
curl -fsSL https://raw.githubusercontent.com/kaanyinaele/routeviewnet/main/install.sh | sudo sh
```

Run the same command again to update. The installer compares the installed version with the
latest GitHub release, verifies the downloaded `.deb` against the published `SHA256SUMS`
when available, and preserves your settings and history during updates. To reinstall the
current version:

```bash
curl -fsSL https://raw.githubusercontent.com/kaanyinaele/routeviewnet/main/install.sh | sudo sh -s -- --reinstall
```

You can also download the `.deb` and `SHA256SUMS` from the
[GitHub Releases](https://github.com/kaanyinaele/routeviewnet/releases) page.

## Usage

After installation:

- The `routeviewnetd` systemd unit is **enabled and started automatically** (opt out with
  `sudo systemctl disable routeviewnetd`).
- Launch **RouteViewNet** from your applications menu, or open
  <http://localhost:4545>.
- If the daemon is stopped, the desktop app offers to start it via a system password prompt.
- Pass a custom daemon address to the desktop app with:

```bash
routeviewnet-gui --url http://127.0.0.1:4545/
```

Useful systemd commands:

```bash
systemctl status routeviewnetd
sudo systemctl restart routeviewnetd
journalctl -u routeviewnetd -f
```

Uninstall behavior:

```bash
sudo dpkg -r routeviewnet   # remove software, keep data and config
sudo dpkg -P routeviewnet   # purge everything, including the system user
```

## Configuration

The installed configuration file is `/etc/routeviewnet/config.yaml`; the annotated default
is in [`packaging/config.yaml`](packaging/config.yaml). Key sections:

```yaml
server:
  host: "127.0.0.1"          # 0.0.0.0 exposes the dashboard to your LAN; no auth in v1
  port: 4545
storage:
  path: "/var/lib/routeviewnet/routeviewnet.db"
  retention_days: 7
collection:
  interval_seconds: 5
  enable_device_discovery: true
  enable_dns_checks: true
  enable_latency_checks: true
  enable_memory_monitoring: true
  enable_process_memory_monitoring: true
  enable_load_monitoring: true
  enable_app_traffic_monitoring: true
checks:
  ping_mode: "auto"          # auto | icmp-dgram | icmp-raw | tcp
alerts:
  webhook_url: ""            # POSTed JSON when an alert opens or resolves
privacy:
  telemetry: false
  store_process_command: false
```

Most settings are hot-reloadable from the dashboard's **Settings** page and take effect on
the next collection cycle. Settings saved from the dashboard are stored in the database and
re-applied at startup, so they take precedence over `config.yaml`.

Four settings cannot change in a running process: `server.host`, `server.port`,
`storage.path`, and `checks.ping_mode`. Changing one returns `restart_required: true`, is
persisted, and takes effect on the next `systemctl restart routeviewnetd`.

## Security and privacy

- The API binds to `127.0.0.1` by default and is served under `/api/v1`.
- **Host-header validation** on every request protects against DNS rebinding.
- **Origin validation** on the WebSocket protects against cross-site WebSocket hijacking.
- Restrictive CORS (no wildcard), strict settings schema, and a 64KB body cap.
- Process command lines are **not stored by default** because they can contain secrets.
- The daemon runs as the dedicated `routeviewnet` system user with systemd sandboxing.
- Per-app traffic attribution uses `CAP_SYS_PTRACE` and `CAP_DAC_READ_SEARCH` to read
  `/proc/<pid>/fd`; it never attaches to or modifies other processes. Note that
  `CAP_DAC_READ_SEARCH` is a broad capability — see the comments in
  [`packaging/systemd/routeviewnetd.service`](packaging/systemd/routeviewnetd.service) for
  how to disable the feature and drop the capabilities.
- Binding to `0.0.0.0` exposes the dashboard to your LAN and triggers a persistent warning:
  **v1 has no authentication and no HTTPS**. Keep it on localhost or a trusted network.

## HTTP API

Base URL: `http://127.0.0.1:4545/api/v1`. Responses are JSON; errors use
`{"error": {"code", "message"}}`. List endpoints use keyset pagination (`limit`, `cursor`).
History endpoints accept `range=15m|1h|6h|24h|7d` and downsample server-side.

Selected endpoints:

| Method & path | Purpose |
|---|---|
| `GET /health` | Status, version, uptime, DB writability, active ping mode |
| `GET /overview` | Health score, rates, check status, memory, load, counts, recent events |
| `GET /interfaces` | Known interfaces (primary flagged) |
| `GET /metrics/bandwidth` | Downsampled bandwidth history |
| `GET /traffic/apps` | Per-app data usage over a range |
| `GET /checks/latency` / `GET /checks/dns` | Recent latency and DNS checks |
| `GET /devices` / `PATCH /devices/{id}` | Discovered devices and labels |
| `GET /alerts` / `GET /events` | Alerts and event log |
| `GET /troubleshoot` | Current rule-based diagnosis |
| `GET /settings` / `POST /settings` | Read/update configuration |
| `POST /notifications/test` | Fire a synthetic alert to all delivery channels |
| `GET /system/*` | Memory, load, top processes, daemon memory |
| `GET /health-score/history` | Health score trend |
| `GET /live` | WebSocket live event stream |

See [docs/api.md](docs/api.md) for request/response details, WebSocket frame types, and
webhook payloads.

## Development

```bash
make test       # gofmt check + go vet + all Go tests
make fmt        # rewrite Go sources with gofmt
make web        # npm ci + build dashboard, stage into internal/web/dist
make build      # build daemon with embedded dashboard
make gui        # build desktop window (needs GTK/WebKit headers)
make all        # web + build + gui
make run        # run locally with ./tmp/config.yaml
make clean      # remove build outputs
```

Local daemon swap helpers (require `sudo`):

```bash
make install-local   # replace installed daemon with ./routeviewnetd
make rollback-local  # restore the packaged binary backup
```

The dashboard uses `npm ci` so builds match `web/package-lock.json` exactly. A placeholder
`internal/web/dist/index.html` is committed so `go build` works before the first web build.

CI runs `gofmt`, `go vet`, `go build ./...`, `go test -race ./...`, the dashboard build, and
`dash -n` checks on maintainer scripts. See [docs/development.md](docs/development.md) for
testing notes and gotchas.

## Packaging and releases

`make deb` builds `routeviewnet_<version>_amd64.deb` at the repository root (the
[`Makefile`](Makefile) VERSION variable injects the version; the intermediate staging tree
under `build/deb/` is where the package is assembled). The package version comes from
`VERSION` in the [`Makefile`](Makefile) (currently `1.0.1`) and is injected into the Debian
control file.

The `.deb` includes:

- `/usr/bin/routeviewnetd` — daemon
- `/usr/lib/routeviewnet/routeviewnet-gui` with `/usr/bin/routeviewnet-gui` wrapper
- systemd unit, default config, desktop entry, icon, and offline docs

To generate a checksum file for a release artifact:

```bash
sha256sum routeviewnet_1.0.1_amd64.deb > SHA256SUMS
```

Upload both the `.deb` and `SHA256SUMS` to the GitHub release; `install.sh` verifies the
download against `SHA256SUMS` when it is published.

## Repository layout

```text
cmd/routeviewnetd/    daemon entrypoint
cmd/routeviewnet-gui/ desktop window (GTK3 + WebKitGTK 4.1 via cgo)
internal/collector/   /proc parsers, ping privilege ladder, DNS checks, ip-neigh discovery
internal/engine/      alert debounce/dedup, health score, explanations, event bus, webhook
internal/storage/     SQLite (WAL), versioned migrations, repositories, retention
internal/api/         chi router, handlers, WebSocket fan-out
internal/scheduler/   per-collector interval loops (hot-reloaded)
internal/web/         embedded dashboard build
web/                  Vite + React + TypeScript + Tailwind + Recharts dashboard
packaging/            systemd unit, Debian scripts, default config, desktop entry
docs/                 architecture, API, development notes, user guide
install.sh            release installer and updater
```

## Known limitations

- Device discovery shows devices visible from this machine (the IPv4 neighbor table), not a
  full LAN scan; IPv6 neighbors are not shown.
- CPU coverage is load average only by design; there is no per-process CPU usage.
- Virtual and VPN interfaces (`tun*`, `wg*`, `tailscale*`, `docker*`, `br-*`, `veth*`, …)
  are excluded from interface stats and primary-interface selection. Override with
  `checks.primary_interface_override`.
- No authentication or HTTPS for LAN access in v1; keep it on localhost or a trusted
  network.
- Built to internal spec v1.2; the `§` references in source comments point at that internal
  build spec, which is not distributed with this repository.

## Contributing

Contributions are welcome:

1. Open an issue to discuss bugs or feature ideas.
2. Create a branch from `main`, make focused changes, and keep commits clear.
3. Run `make test` and, for dashboard changes, `cd web && npm run build`.
4. Open a pull request describing the change and how you tested it.

Please avoid including secrets, personal network details, or unredacted logs in issues and
pull requests.

## License

MIT. See [LICENSE](LICENSE).
