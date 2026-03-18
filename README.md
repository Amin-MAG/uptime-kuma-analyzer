# uptime-analyzer

A CLI tool to analyze and summarize monitoring data from an [Uptime Kuma](https://github.com/louislam/uptime-kuma) database.

## Supported Databases

- [x] SQLite
- [ ] PostgreSQL
- [ ] MariaDB

## Quick Start

### Build from source

```bash
go build -o uptime-analyzer .
./uptime-analyzer summary -d /path/to/kuma.db
```

### Run with Docker

```bash
# Drops you into a shell with the analyzer and your database ready
./run.sh /path/to/kuma.db

# Then run commands interactively inside the container
uptime-analyzer summary
uptime-analyzer uptime -p 30d
uptime-analyzer monitor 6
```

### Run with Make

```bash
make build
./uptime-analyzer summary
```

## Getting the Database

Copy `kuma.db` from your Uptime Kuma instance:

```bash
# SCP
scp user@server:/path/to/uptime-kuma/data/kuma.db .

# Docker
docker cp uptime-kuma:/app/data/kuma.db .

# Kubernetes
kubectl cp <pod>:/app/data/kuma.db ./kuma.db
```

## Demo

```
╔══════════════════════════════════════════════════════════════╗
║              Uptime Kuma - Monitoring Summary               ║
╚══════════════════════════════════════════════════════════════╝

  Monitors:       27 total, 27 active
  Heartbeats:     63630 total
  Data Range:     2025-10-10 23:58 to 2026-03-17 23:34
  Overall Uptime: 99.11%
  Total Incidents: 344

────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────
  ID   Name                   Active     Uptime %   Up (hrs) Down (hrs)   Avg Ping  Incidents Tags
────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────
  1    Telecomment            yes          80.00%     3009.5      752.5      337 ms         13 bot
  3    Chat Ali               yes          78.66%     2980.4      808.5      335 ms         15 bot
  4    Schotify               yes          87.03%     1610.3      240.0      305 ms         18 bot
  6    Amin Web               yes          80.70%     3057.8      731.4      872 ms         13 web
  9    Traefik                yes          81.89%     3102.4      686.2      397 ms         12 Cluster
  11   Shares                 yes          75.10%     2845.2      943.6      399 ms         13 Database
  12   Portainer              yes          79.74%     3020.9      767.6      599 ms         10 Cluster
  13   N8N                    yes          79.45%     3009.6      778.5      417 ms         14 app
  17   Jellyfin               yes          79.76%      652.5      165.6      625 ms         14 app
  19   Grafana                yes          99.29%      515.0        3.7      649 ms         13 Cluster, Monitoring
  20   Files                  yes          81.39%     3009.1      688.0      396 ms         11 app
  24   Beszel                 yes          99.46%      617.7        3.3      387 ms          9 app
  25   Open WebUI             yes          99.56%      601.7        2.7      452 ms         10 app
  26   MD2AZW3                yes          99.46%      527.1        2.9      320 ms         12 app
  27   Karakeep               yes          99.44%      516.8        2.9      732 ms         14 app
  28   Meilisearch UI         yes          99.44%      516.4        2.9      420 ms         16 app
  29   Meilisearch            yes          99.42%      516.2        3.0      332 ms         16 app
  30   Homepage               yes          99.42%      464.0        2.7      337 ms         11 web
  31   Auth K8s               yes          99.12%      298.1        2.6      342 ms         20 app, Cluster
  32   Comfy UI               yes          99.06%      297.7        2.8      441 ms         16 app
  35   Longhorn UI            yes          98.96%      236.9        2.5      347 ms         17 Cluster, Storage
  36   Headlamp Dashboard     yes          99.02%      228.5        2.2      335 ms         10 Cluster
  37   Caveshare              yes          98.85%      189.2        2.2      302 ms         16 bot
  38   Excalidraw             yes          99.32%      143.4        1.0      369 ms         18 app
  39   OTEL Collector         yes          96.10%      132.0        5.3      609 ms         10 app
  40   Crowdsec               yes          99.82%       26.9        0.0      481 ms          3 Cluster, Security
  41   Loki                   yes         100.00%        1.0        0.0      428 ms          0 Database, Monitoring

  Summary by Tag
────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────
  Tag               Monitors   Uptime %   Up (hrs) Down (hrs)   Avg Ping  Incidents
────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────
  Cluster                  7     83.53%     7428.8     1464.9      492 ms         85
  Database                 2     75.10%     2846.1      943.6      399 ms         13
  Monitoring               2     99.29%      516.0        3.7      649 ms         13
  Security                 1     99.82%       26.9        0.0      481 ms          3
  Storage                  1     98.96%      236.9        2.5      347 ms         17
  app                     13     86.71%    10838.4     1661.6      430 ms        180
  bot                      4     81.20%     7789.5     1803.2      329 ms         62
  web                      2     82.75%     3521.8      734.1      807 ms         24
```

## Commands

### `summary`

Overall dashboard with per-monitor and per-tag metrics: uptime %, uptime/downtime hours, avg ping, incident counts.

```bash
./uptime-analyzer summary
```

### `monitors`

List all monitors with type, check interval, and full URL.

```bash
./uptime-analyzer monitors
```

### `monitor <id>`

Detailed stats for a single monitor: total checks, uptime/downtime hours, response times (avg/min/max/P95), and all incidents.

```bash
./uptime-analyzer monitor 6
```

### `uptime`

Uptime report for all monitors over a given period. Shows uptime %, up/down hours, avg ping, and incident counts.

```bash
./uptime-analyzer uptime                # all time
./uptime-analyzer uptime -p 24h         # last 24 hours
./uptime-analyzer uptime -p 7d          # last 7 days
./uptime-analyzer uptime -p 30d         # last 30 days
./uptime-analyzer uptime -p 90d         # last 90 days
```

### `incidents`

Show all downtime incidents across all monitors or filtered to one. Includes monitor name, timestamps, duration, and full error message.

```bash
./uptime-analyzer incidents             # all monitors
./uptime-analyzer incidents -m 6        # monitor ID 6 only
```

### `response-times <id|all>`

Daily response time breakdown (avg, min, max, up/down counts, daily uptime %) with a summary total row.

```bash
./uptime-analyzer response-times 6      # single monitor
./uptime-analyzer response-times all    # all monitors
```

## Global Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-d, --db` | `kuma.db` | Path to the Uptime Kuma SQLite database |

## Project Structure

```
├── main.go                          # Entrypoint
├── cmd/                             # CLI commands (cobra)
│   ├── root.go
│   ├── summary.go
│   ├── monitors.go
│   ├── monitor.go
│   ├── uptime.go
│   ├── incidents.go
│   └── response_times.go
├── internal/
│   ├── models/models.go             # Data types
│   ├── datasource/
│   │   ├── datasource.go            # DataSource interface
│   │   └── sqlite.go                # SQLite implementation
│   └── analyzer/analyzer.go         # Analysis logic
├── Dockerfile
├── run.sh                           # Docker run helper
└── Makefile
```
