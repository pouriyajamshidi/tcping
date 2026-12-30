# Observing tcping

tcping can send probes and stats over OTLP (to [Prometheus](https://prometheus.io/), [Grafana Alloy](https://grafana.com/docs/alloy/latest/), or the [OpenTelemetry Collector](https://opentelemetry.io/docs/collector/)) or directly to [InfluxDB](https://www.influxdata.com/).

This folder has ready-to-run Docker Compose stacks and Grafana dashboards so you can try each backend locally or copy configs into your own setup.

> [!WARNING]
> All passwords and tokens in this folder are throwaway plain-text values for local testing. Do not reuse them or expose these stacks on an untrusted network.

## Table of Contents

- [Quick start](#quick-start)
- [Screenshots](#screenshots)
- [Point your own tcping at it](#point-your-own-tcping-at-it)
- [Use with your own stack](#use-with-your-own-stack)
- [Metrics reference](#metrics-reference)
- [Troubleshooting](#troubleshooting)

---

## Quick start

Pick a compose file for the pipeline you want to test:

| File                     | Pipeline                                                 |
| ------------------------ | -------------------------------------------------------- |
| `compose.prometheus.yml` | `tcping` -> Prometheus                                   |
| `compose.alloy.yml`      | `tcping` -> Grafana Alloy -> Prometheus                  |
| `compose.otelcol.yml`    | `tcping` -> OpenTelemetry Collector -> Prometheus        |
| `compose.influxdb.yml`   | `tcping` -> InfluxDB                                     |

Start one stack:

```bash
cd docs/observability && docker compose -f compose.prometheus.yml up -d
```

Or combine several files to compare them side by side (shared services like Grafana, Prometheus, and `udp-echo` only start once):

```bash
cd docs/observability && \
  docker compose -f compose.prometheus.yml -f compose.alloy.yml -f compose.otelcol.yml -f compose.influxdb.yml up -d
```

Once up, open the services you started:

| Service                 | URL / Endpoint                  | Notes                                                                 |
| ----------------------- | ------------------------------- | --------------------------------------------------------------------- |
| Grafana                 | <http://localhost:3000>         | No login needed to view. Sign in as `admin` / `admin` to edit panels  |
| Prometheus              | <http://localhost:9090>         | OTLP receiver at `/api/v1/otlp`                                       |
| Grafana Alloy           | <http://localhost:4318>         | OTLP HTTP input; health UI at <http://localhost:12346>                |
| OpenTelemetry Collector | <http://localhost:4319>         | OTLP HTTP input (4319 on host so it does not clash with Alloy)        |
| InfluxDB                | <http://localhost:8086>         | User `tcping`, password `tcping-dev-password`, org `home`, bucket `tcping`, token `tcping-dev-token` |

Each compose file starts 4 sample tcping runs so every dashboard row has live data right away:

- `github.com:443` over TCP from two fake locations (`brussels`, and `tokyo` with `--resolve-every-probe` to fill in **Name resolution**)
- `https://cloudflare.com` with `--full-page` to fill in **HTTP**
- `udp://udp-echo:9999` against a local `tcping --udp-server` container to fill in **UDP**

Stop `udp-echo` if you want to watch an outage happen live:

```bash
docker compose -f compose.prometheus.yml stop udp-echo
```

When you are done, pass the same `-f` flags to tear it down:

```bash
docker compose -f compose.prometheus.yml down -v
```

Leave off `-v` to keep stored metrics (retained for 6 hours).

---

## Screenshots

Grafana comes provisioned with two dashboards that share the exact same layout: **tcping (Prometheus)** for `--otlp` runs, and **tcping (InfluxDB)** for `--influxdb` runs.

Each dashboard has 6 rows: **Probes** and **Uptime and downtime** start open, while **The run**, **Name resolution**, **HTTP**, and **UDP** start collapsed.

### Probes

![The Probes row of the InfluxDB dashboard](../Images/observability/dashboard-influxdb-probes.png)

### Outage and recovery (stopping `udp-echo`)

![A target going down and coming back](../Images/observability/dashboard-outage.gif)

<details>
<summary><b>Click to see more dashboard screenshots</b></summary>

### Live probe updates

![Probes arriving as they happen](../Images/observability/dashboard-live.gif)

---

### Uptime and downtime

![The uptime and downtime row of the InfluxDB dashboard](../Images/observability/dashboard-influxdb-uptime.png)

---

### The run

![The run row of the InfluxDB dashboard](../Images/observability/dashboard-influxdb-the-run.png)

---

### Name resolution (`--resolve-every-probe` or `-r`)

![The name resolution row of the InfluxDB dashboard](../Images/observability/dashboard-influxdb-name-resolution.png)

---

### HTTP (`http://` / `https://` targets)

![The HTTP row of the InfluxDB dashboard](../Images/observability/dashboard-influxdb-http.png)

---

### UDP (`udp://` targets)

![The UDP row of the InfluxDB dashboard](../Images/observability/dashboard-influxdb-udp.png)

---

### Prometheus dashboard (`compose.prometheus.yml`)

![The Probes row of the Prometheus dashboard](../Images/observability/dashboard-prometheus-probes.png)

</details>

---

## Point your own tcping at it

The local stack accepts metrics from any tcping process, not just its own containers:

```bash
# Straight to Prometheus
tcping --otlp http://localhost:9090/api/v1/otlp example.com 443

# Through Alloy (use port 4319 for the OpenTelemetry Collector)
tcping --otlp http://localhost:4318 example.com 443

# Straight to InfluxDB
export INFLUXDB_TOKEN=tcping-dev-token && \
  tcping --influxdb http://localhost:8086 --influxdb-org home --influxdb-bucket tcping example.com 443
```

One tcping run sends to one backend. Start a second run if you want to send the same target to both.

### Probing from multiple machines

Every metric includes a `source` label (defaults to the machine's hostname) so multiple machines probing the same target stay on separate series. Use `--source-label` to set a custom name or simulate multiple locations on one host:

```bash
tcping --otlp http://localhost:4318 --source-label brussels example.com 443
tcping --otlp http://localhost:4318 --source-label tokyo example.com 443
```

Use the **Source** dropdown at the top of either dashboard to filter by machine.

---

## Use with your own stack

- **Prometheus directly:** start Prometheus with `--web.enable-otlp-receiver` and point `--otlp` at `http://your-prometheus:9090/api/v1/otlp`.
- **Grafana Alloy or OpenTelemetry Collector:** copy [`config.alloy`](config.alloy) or [`otelcol.yaml`](otelcol.yaml) and change the remote-write URL to your Prometheus server. Prometheus needs `--web.enable-remote-write-receiver` enabled. For the collector, use the `contrib` image and the `prometheus_remote_write` exporter name (the older `prometheusremotewrite` name is deprecated).
- **Hosted OTLP backends:** pass auth headers with `--otlp-header "Authorization: Bearer <token>"` or the `OTLP_HEADER` environment variable.
- **InfluxDB:** no collector needed. tcping writes line protocol straight to InfluxDB v2 or v3. Pass the token via `INFLUXDB_TOKEN` (keeps it out of shell history) or `--influxdb-token` (overrides the env var).

### Import a dashboard into your own Grafana

Both dashboards use a **Data source** dropdown, so you do not need to edit any JSON:

1. In Grafana, go to **Dashboards -> New -> Import**.
2. Paste `grafana/dashboards/tcping-prometheus.json` (works for Prometheus, Alloy, and the collector) or `grafana/dashboards/tcping-influxdb.json` and click **Load**.
3. Pick a folder and click **Import**.

Notes:

- If your InfluxDB bucket is not named `tcping`, update the `bucket` variable under **Dashboard settings -> Variables**.
- If you only import one dashboard, remove the link to the other under **Dashboard settings -> Links**.
- Edits made in the local playground Grafana live in its Docker volume and are lost on `down -v`. Export the JSON over `grafana/dashboards/` to save changes.

> [!IMPORTANT]
> The InfluxDB dashboard uses **Flux**, so it requires an InfluxDB **v2** data source configured for Flux. tcping writes to InfluxDB **v3** without issues, but v3 removed Flux, so the dashboard panels will stay empty on v3. Use the Prometheus side if you are on InfluxDB v3.

---

## Metrics reference

### Sending and buffering

- **Probe batching (`--send-interval`, default `5s`):** the longest a probe waits before it is sent. A batch goes out sooner when it is full, at 1,000 items or at `--max-unsent` if that is lower. After a failed send, tcping waits for the next interval before it tries again. Sending happens in the background, so a slow backend never delays probing. Keep this under `10s` for the InfluxDB dashboard (or below **Max gap** on Prometheus) so recent probes do not show as missing.
- **Periodic stats (`--stats-interval`, default `10s`):** sends the full run summary along with the next probe (packet loss, min/avg/max/stddev latency, uptime/downtime totals and streaks, last probe timestamps, DNS retries/changes, and run start/duration/end). Timestamps are epoch milliseconds.
- **Outage buffer (`--max-unsent`, default `10000`):** if the backend is down or returns 5xx/429, tcping keeps up to `10,000` unsent items in memory (~5 MB for OTLP, ~2 MB for InfluxDB), where a probe is about one item, or four and more with OTLP, drops the oldest past the limit with a warning, and flushes everything left on exit.

### OTLP (Prometheus, Alloy, Collector)

All three paths produce identical metric names and labels (`source`, `target`, `port`, `protocol`):

- **Every probe:** `tcping_probe_success`, `tcping_probe_rtt_milliseconds`, `tcping_probes_total`
- **HTTP(S) probes:** status code, connect/TLS/first-byte/download timings, page size (`--full-page`), and days left on the TLS certificate
- **UDP probes:** reply size, whether the payload was echoed back, and whether the port was unreachable
- **Target IP (`tcping_target_address`):** always `1` with an `ip` label. It is a separate metric so DNS IP changes (with `-r` or `--resolve-every-probe`) do not split your main probe series into fragments.

See which IPs a target has resolved to:

```promql
tcping_target_address{target="github.com"}
```

Join the IP onto probe latencies (only works when the target resolves to one IP at a time, not round-robin):

```promql
tcping_probe_rtt_milliseconds * on (source, target, port) group_left (ip) tcping_target_address
```

### InfluxDB

All probe measurements are tagged with `source`, `target`, `port`, and `protocol`:

| Measurement              | Contents                                                                                      |
| ------------------------ | --------------------------------------------------------------------------------------------- |
| `tcping_tcp`             | `success`, `rtt_ms`, `ip` (field, not tag, so IP changes do not split series), probe counts, `reason` on failure |
| `tcping_http`            | Same as TCP plus status code, connect/TLS/first-byte/download timings, page size, cert days   |
| `tcping_udp`             | Same as TCP plus probe number, reply size, echoed flag, and refused flag                      |
| `tcping_statistics`      | Periodic run summary                                                                          |
| `tcping_uptime` / `tcping_downtime` | Each completed uptime or downtime streak                                           |
| `tcping_name_resolution` | Each hostname lookup and its timing                                                           |

<details>
<summary><b>How the dashboards handle long time ranges and gaps</b></summary>

- **Downsampling:** on long time ranges, points are folded per bucket so graphs stay fast: timings keep the slowest probe (spikes stay visible), probe result marks failure if any probe failed, sizes average, status/streaks take the max, and counters take the latest.
- **Gap detection (InfluxDB):** lines break and probe result shows no reply whenever a gap is more than 3 seconds longer than the run's usual interval, when a run stops reporting, or on startup points (so short power cuts still show up).
- **Gap detection (Prometheus):** uses the **Max gap** dropdown (default `5s`) for the same behavior. Set **Max gap** above your `-i` interval if you probe slower than every 5 seconds.

</details>

---

## Troubleshooting

- **Check container logs:** run `docker compose -f compose.influxdb.yml logs tcping-influxdb-tcp-brussels` (each container prints one startup line showing target and destination). For Alloy, check component health at <http://localhost:12346>; for the collector, check `docker compose -f compose.otelcol.yml logs otelcol`.
- **Watch `stderr` for write errors:** a failed write (like a bad token) does not stop probing; tcping logs the error to `stderr` and keeps going.
- **InfluxDB auth errors after editing compose settings:** InfluxDB only reads `DOCKER_INFLUXDB_INIT_*` on first boot. Run `docker compose -f compose.influxdb.yml down -v` and start again to apply changes.
- **Empty dashboard:** make sure you opened the dashboard matching your flag (`--otlp` -> **tcping (Prometheus)**, `--influxdb` -> **tcping (InfluxDB)**).
- **Summary panels blank at first:** they populate after the first `--stats-interval` push (10 seconds by default).
- **Specific rows or columns empty:**
  - **Name resolution** needs `--resolve-every-probe` or `-r` re-resolution after startup.
  - **HTTP** download time and page size need `--full-page`.
  - **Uptime/downtime totals and streaks** only update when a target changes state (same as pressing `Enter` in the terminal).
  - The **ended** column in **The run** only fills in once a run exits.
