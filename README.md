# syspulse

Lightweight, zero-bloat system monitoring daemon and single-page dashboard for Linux home servers.

Built with **Go** and **SQLite (WAL)** to collect system metrics at a steady 5-second interval with minimal CPU and memory overhead, exposed over local and Tailscale interfaces by default.

## Key Features

- **5-Second Sampling Loop:** Captures CPU usage, load average, memory, root disk usage, and network throughput deltas without heavy external agents.
- **SQLite WAL Storage:** Stores time-series snapshots in a single local file with automatic retention cleanup.
- **Single-Page Web UI:** Responsive dashboard built for both desktop and mobile viewports (`1h` / `6h` / `24h` views).
- **Private-First Binding:** Designed to bind to `127.0.0.1` and Tailscale (`100.x.y.z`) rather than exposing raw telemetry publicly.

## Planned Architecture

```text
syspulse/
├── cmd/
│   └── agent/       # Config, binding, 5s collection loop, graceful shutdown
├── internal/
│   ├── collector/   # /proc, disk, network, and security summary collectors
│   ├── store/       # SQLite WAL initialization, writes, retention pruning
│   └── web/         # JSON API & embedded single-page dashboard
└── go.mod
```

## Quick Start (Development)

```bash
go run ./cmd/agent
```

## Roadmap

- [x] Project structure & baseline architecture
- [ ] Phase 1: 5-second metric collector & delta calculation verification
- [ ] Phase 2: SQLite WAL persistence & `/api/latest`, `/api/history` endpoints
- [ ] Phase 3: Single-page dashboard UI & Tailscale/localhost binding
- [ ] Phase 4: `systemd` service & SSH/UFW summary metrics

## License

MIT