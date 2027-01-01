<div align="center" style="width: 100%;">
 <img alt="tcping" src="docs/Artwork/tcping_avatar_v3.jpeg" style="width:70%;">
</div>

# TCPING

![Download](https://img.shields.io/github/downloads/pouriyajamshidi/tcping/total.svg?label=DOWNLOADS&logo=github)
![Docker Pulls](https://img.shields.io/docker/pulls/pouriyajamshidi/tcping)
![CodeFactor](https://www.codefactor.io/repository/github/pouriyajamshidi/tcping/badge)
![Go](https://github.com/pouriyajamshidi/tcping/actions/workflows/codeql-analysis.yml/badge.svg)
![Tests](https://github.com/pouriyajamshidi/tcping/actions/workflows/test.yml/badge.svg)
![Release](https://github.com/pouriyajamshidi/tcping/actions/workflows/release.yml/badge.svg)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/pouriyajamshidi/tcping)
![Latest release](https://img.shields.io/github/v/release/pouriyajamshidi/tcping)
[![Sponsor](https://img.shields.io/static/v1?label=Sponsor&message=%E2%9D%A4&logo=GitHub&color=%23fe8e86)](https://github.com/sponsors/pouriyajamshidi)

A cross-platform ping program using `TCP`, `UDP` or `HTTP(S)` instead of `ICMP`, inspired by Linux's ping utility.

If tcping saves you time, consider [sponsoring the project](https://github.com/sponsors/pouriyajamshidi).

> [!TIP]
> This document is also available in [中文](docs/readme/README.cn.md), [日本語](docs/readme/README.ja.md), [한국어](docs/readme/README.ko.md), [فارسی](docs/readme/README.fa.md), [Deutsch](docs/readme/README.de.md), [Français](docs/readme/README.fr.md), [Nederlands](docs/readme/README.nl.md) and [Español](docs/readme/README.es.md).

- Works like `ping` when `ICMP` is blocked, leveraging `TCP`, `HTTP(S)` or `UDP`.
- Reports packet loss, latency stats (min, avg, max, stddev), and the longest uptime and downtime.
- Press `Enter` at any time to print stats without stopping the program.
- Outputs in **colored**, **plain**, **JSON**, **CSV** or **sqlite3**, or sends metrics to **OTLP** (Prometheus, Grafana Alloy, OpenTelemetry Collector) and **InfluxDB**.
- Inspects `HTTP(S)` status codes, TLS version and cipher, certificate expiry, and connect/TLS/first-byte timings.
- Retries hostname resolution after failures (`-r`) or on every probe (`--resolve-every-probe`) with lookup timings, useful for testing DNS load balancing and GSLB.
- Lets you pick the source interface, timeout, interval, DNS server, proxy, and `IPv4` or `IPv6`.
- Provides detailed reporting of all _successful_ and _unsuccessful_ events during its run.
- Auto-completions for available flags and interfaces

---

## Table of Contents

- [Demos](#demos)
- [Download and Installation](#download-and-installation)
- [Usage](#usage)
- [Flags](#flags)
- [Contributing](#contributing)
- [Help The Project](#help-the-project)
- [License](#license)

---

## Demos

### Basic usage

![tcping](docs/Images/gifs/tcping.gif)

<details>
<summary><b>Click to see more demos</b></summary>

### Timestamped probes over IPv4 (`-D -4`)

![tcping timestamp example](docs/Images/gifs/tcping_timestamp.gif)

---

### Plain output, stats only on Enter (`--no-color --no-stats`)

![tcping plain output example](docs/Images/gifs/tcping_plain.gif)

---

### Retry hostname lookup (`-r`)

![tcping resolve example](docs/Images/gifs/tcping_resolve.gif)

---

### JSON output (`-j --pretty`)

![tcping json example](docs/Images/gifs/tcping_json_pretty.gif)

---

### Streaming JSON to a collector (`--json-url --json-server`)

![tcping JSON streaming example](docs/Images/gifs/tcping_json_stream.gif)

---

### Hostname resolution timing (`--resolve-every-probe`)

![tcping resolution timing example](docs/Images/gifs/tcping_dns_timing.gif)

---

### Source interface (`-I`)

![tcping interface example](docs/Images/gifs/tcping_interface.gif)

---

### HTTP(S) probes

![tcping HTTP example](docs/Images/gifs/tcping_http.gif)

---

### HTTP(S) probe details (`-v`)

![tcping HTTP verbose example](docs/Images/gifs/tcping_http_verbose.gif)

---

### Skipping certificate verification (`--insecure`)

![tcping skip TLS example](docs/Images/gifs/tcping_skip_tls.gif)

---

### Probes through a proxy (`--proxy`)

![tcping proxy example](docs/Images/gifs/tcping_proxy.gif)

---

### UDP probes against a UDP server (`--udp-server`)

![tcping UDP example](docs/Images/gifs/tcping_udp.gif)

---

### Only failed probes (`--failures-only`)

![tcping failures only example](docs/Images/gifs/tcping_failures_only.gif)

</details>

---

## Download and Installation

| Platform       | Install                                                                                              |
| -------------- | ---------------------------------------------------------------------------------------------------- |
| Windows        | `winget install pj.tcping`                                                                           |
| macOS          | `brew install pouriyajamshidi/tap/tcping`                                                            |
| Linux          | [Package repositories](#linux-package-repositories), one-line install, or package files below        |
| BSD            | Prebuilt binary from the [releases page](https://github.com/pouriyajamshidi/tcping/releases/latest/) |
| Nix            | `nix profile install github:pouriyajamshidi/tcping`                                                  |
| Docker         | `docker run -it pouriyajamshidi/tcping example.com 443`                                              |
| Go (`1.27.5+`) | `go install github.com/pouriyajamshidi/tcping/v3@latest`                                             |

Static binaries for all platforms and architectures are on the [releases page](https://github.com/pouriyajamshidi/tcping/releases/latest/).

> [!NOTE]
> On Windows, `--sqlite` is not supported, and Windows Defender may show a false positive (common for Go binaries; see the [Go FAQ](https://go.dev/doc/faq#virus)).

### Linux package repositories

Adding the repo lets your package manager handle installs and updates.

**Debian / Ubuntu:**

```bash
sudo install -d /etc/apt/keyrings &&
  sudo curl -fsSL https://packages.thegraynode.io/keys/pouriyajamshidi.gpg -o /etc/apt/keyrings/pouriyajamshidi.gpg &&
  echo "deb [signed-by=/etc/apt/keyrings/pouriyajamshidi.gpg] https://packages.thegraynode.io/deb ./" | sudo tee /etc/apt/sources.list.d/pouriyajamshidi.list &&
  sudo apt update &&
  sudo apt install tcping
```

**Fedora / RHEL / CentOS:**

```bash
sudo curl -fsSL https://packages.thegraynode.io/rpm/pouriyajamshidi.repo -o /etc/yum.repos.d/pouriyajamshidi.repo &&
  sudo dnf install tcping
```

**Alpine:**

```bash
sudo curl -fsSL https://packages.thegraynode.io/keys/pouriyajamshidi.rsa.pub -o /etc/apk/keys/pouriyajamshidi.rsa.pub &&
  echo "https://packages.thegraynode.io/apk" | sudo tee -a /etc/apk/repositories &&
  sudo apk update &&
  sudo apk add tcping
```

**Arch / Manjaro (AUR):**

```bash
yay -S pj.tcping
```

> [!NOTE]
> The AUR package is not published yet because AUR registrations are closed for now. Use the `.pkg.tar.zst` package file or the one-line install until then.

<details>
<summary><b>Linux one-line install</b></summary>

```bash
cd /tmp &&
  ARCH=$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/') &&
  curl -fLO "https://github.com/pouriyajamshidi/tcping/releases/latest/download/tcping-linux-$ARCH.tar.gz" &&
  tar -xf "tcping-linux-$ARCH.tar.gz" &&
  sudo install tcping /usr/local/bin/ &&
  tcping --version
```

</details>

<details>
<summary><b>Linux package files (.deb, .rpm, .pkg.tar.zst, .apk)</b></summary>

Download the package for your distro from the [releases page](https://github.com/pouriyajamshidi/tcping/releases/latest/) (swap `amd64` for `arm64` on ARM):

| Distro               | Package                    | Install                                             |
| -------------------- | -------------------------- | --------------------------------------------------- |
| Debian, Ubuntu       | `tcping-amd64.deb`         | `sudo apt install -y ./tcping-amd64.deb`            |
| Fedora, RHEL, CentOS | `tcping-amd64.rpm`         | `sudo dnf install -y ./tcping-amd64.rpm`            |
| Arch, Manjaro        | `tcping-amd64.pkg.tar.zst` | `sudo pacman -U ./tcping-amd64.pkg.tar.zst`         |
| Alpine               | `tcping-amd64.apk`         | `sudo apk add --allow-untrusted ./tcping-amd64.apk` |

All four install both `tcping` and its shell completions. Use `yum` if `dnf` is not installed.

</details>

<details>
<summary><b>Manual install, Nix, Docker, x-cmd, and building from source</b></summary>

**Windows (manual):** Extract the zip from the [releases page](https://github.com/pouriyajamshidi/tcping/releases/latest/) and put `tcping.exe` in a folder on your `PATH` (such as `C:\Windows\System32`).

**BSD / Linux (manual):**

```bash
curl -fLO https://github.com/pouriyajamshidi/tcping/releases/latest/download/tcping-freebsd-amd64.tar.gz &&
  tar -xf tcping-freebsd-amd64.tar.gz &&
  chmod +x tcping &&
  sudo mv tcping /usr/local/bin/
```

**Nix:**

```bash
nix run github:pouriyajamshidi/tcping -- example.com 80   # run without installing
nix profile install github:pouriyajamshidi/tcping         # install with completions
```

**Docker:**

```bash
docker pull pouriyajamshidi/tcping:latest
# or from GitHub Container Registry
docker pull ghcr.io/pouriyajamshidi/tcping:latest
```

**x-cmd:**

```bash
x tcping example.com 80   # run directly without installing
```

**Build from source:**

```bash
make build   # places the binary in build/
```

</details>

<details>
<summary><b>Shell completions (bash, zsh, fish, PowerShell)</b></summary>

Homebrew, Nix, and the Linux packages install completions for you. Otherwise, generate them with `--completions <shell>` and restart your shell:

- **bash:**

  ```bash
  tcping --completions bash | sudo tee /usr/share/bash-completion/completions/tcping >/dev/null
  ```

- **zsh:**

  ```bash
  tcping --completions zsh | sudo tee /usr/share/zsh/site-functions/_tcping >/dev/null
  ```

- **fish:**

  ```bash
  mkdir -p ~/.config/fish/completions &&
    tcping --completions fish > ~/.config/fish/completions/tcping.fish
  ```

- **PowerShell** (single-dash flags need PowerShell 7):

  ```powershell
  New-Item -ItemType Directory -Force (Split-Path $PROFILE) | Out-Null
  Add-Content $PROFILE "tcping --completions powershell | Out-String | Invoke-Expression"
  ```

</details>

---

## Usage

Give **tcping** a target and a port to start probing:

```bash
tcping www.example.com 443
tcping www.example.com:443          # host:port works too
tcping 192.168.1.1:80
tcping '[2001:db8::1]:443'          # quote IPv6 brackets for your shell
tcping https://www.example.com      # HTTP(S)
tcping udp://127.0.0.1 53           # UDP
tcping tcp://www.example.com 443    # explicit TCP
```

Common options:

```bash
tcping www.example.com 443 -c 5            # stop after 5 probes
tcping www.example.com 443 -i 2 -t 5       # 2s interval, 5s timeout
tcping www.example.com 443 -I eth2         # probe from a specific interface
tcping www.example.com 443 -4              # force IPv4 (or -6 for IPv6)
tcping www.example.com 443 -D              # add timestamps
tcping www.example.com 443 -r 5            # re-resolve DNS after 5 failures
```

Output formats:

```bash
tcping www.example.com 443 -j              # JSON (add --pretty to format)
tcping www.example.com 443 --no-color      # plain text
tcping www.example.com 443 --csv out.csv   # CSV file
tcping www.example.com 443 --sqlite out.db # sqlite3 database
```

With Docker:

```bash
docker run -it pouriyajamshidi/tcping:latest example.com 443
```

> [!TIP]
> Press `Enter` while tcping is running to print the current stats without stopping.

Like `ping`, **tcping** exits `0` if at least one probe succeeded and `1` if none did, so you can use it in scripts: `tcping -c 1 www.example.com 443 && echo up`.

### HTTP(S)

Pass a URL to probe over HTTP(S). By default tcping reads only the response headers, not the body, and uses port `80` or `443` unless you specify another:

```bash
tcping https://www.example.com/health
tcping http://www.example.com:8080/health
tcping https://www.example.com/health -v            # HTTP/TLS details and timings
tcping https://self-signed.example.com --insecure   # skip certificate checks
tcping https://www.example.com --full-page -v       # time the full page download
```

### Proxies

Use `--proxy` to send TCP and HTTP(S) probes through an `http://`, `https://`, `socks5://` or `socks5h://` proxy. Proxy environment variables (`HTTP_PROXY`, `HTTPS_PROXY`, `NO_PROXY`) are ignored.

```bash
tcping https://www.example.com --proxy http://proxy.example.com:3128
tcping db.example.com 5432 --proxy socks5://user:password@127.0.0.1:1080
```

You can also open a quick SOCKS5 proxy over SSH with `ssh -D 1080 bastion.example.com`.

The proxy resolves the target's hostname itself, so `-r` and `--resolve-every-probe` cannot be used with `--proxy`, while `-4`, `-6`, `--dns-server`, and `--insecure` apply to the proxy connection. UDP probes do not use proxies.

### UDP

Because UDP has no handshake, a probe only succeeds if the other side replies. Run `--udp-server` on the target machine to echo probes back:

```bash
# on the target machine
tcping --udp-server 0.0.0.0 9999

# on the probing machine
tcping udp://target.example.com 9999 -v
```

With `-v`, each reply prints its probe number so you can spot dropped packets. Refused ports report `port unreachable` on Linux, macOS, and BSD (on Windows, Go suppresses that error, so refused probes time out instead).

### Streaming JSON to a server

Pass `--json-url` to `POST` every JSON event to an HTTP endpoint as it happens (no need to also pass `-j`). Run `--json-server` on the collecting machine if you want a built-in receiver that prints events to `stdout`:

```bash
# on the collecting machine
tcping --json-server 0.0.0.0 8000 > events.jsonl

# on the probing machine
tcping www.example.com 443 --json-url http://collector:8000/tcping --source-label brussels
```

If the collector is down or returns a 5xx/429, tcping keeps probing and buffers up to `10,000` unsent events by default (change with `--max-unsent`).

### Metrics (OTLP and InfluxDB)

Send probes and periodic stats as metrics to Prometheus, Grafana Alloy, the OpenTelemetry Collector, or InfluxDB:

```bash
# OTLP to Prometheus (started with --web.enable-otlp-receiver)
tcping www.example.com 443 --otlp http://localhost:9090/api/v1/otlp

# OTLP to Alloy / OpenTelemetry Collector (with an optional auth header)
export OTLP_HEADER="Authorization: Bearer your-api-token" &&
  tcping www.example.com 443 --otlp http://localhost:4318 --source-label brussels

# InfluxDB v2 or v3
export INFLUXDB_TOKEN=your-api-token &&
  tcping www.example.com 443 --influxdb http://localhost:8086 --influxdb-org home --influxdb-bucket tcping
```

Each machine identifies itself with the `source` label (defaults to its hostname, or set `--source-label`). See [docs/observability](docs/observability/README.md) for all metric names, queries, and ready-to-run Grafana stacks.

---

## Flags

Flags can go before or after the target, with one or two dashes (`-c 5` and `--c 5` are the same). Run `tcping -h` for the full help text.

### Probing

| Flag            | Default          | Description                                                          |
| --------------- | ---------------- | -------------------------------------------------------------------- |
| `-c <n>`        | no limit         | Stop after `<n>` probes                                              |
| `-i <seconds>`  | `1`              | Interval between probes (decimals allowed, e.g. `0.5`)               |
| `-t <seconds>`  | `1` (`3` HTTP/S) | Timeout per probe (`0` for infinite)                                 |
| `-4`            |                  | Force IPv4                                                           |
| `-6`            |                  | Force IPv6                                                           |
| `-I <name\|IP>` |                  | Source interface name or IP address for probes and DNS               |
| `--proxy <URL>` |                  | Proxy URL for TCP and HTTP(S) (`http`, `https`, `socks5`, `socks5h`) |

> [!TIP]
> Without `-4` or `-6`, tcping picks a reachable address family automatically. With `-I`, the interface's address family wins.

### Name resolution

| Flag                      | Default | Description                                          |
| ------------------------- | ------- | ---------------------------------------------------- |
| `-r <n>`                  | never   | Re-resolve hostname after `<n>` consecutive failures |
| `--resolve-every-probe`   |         | Resolve hostname before every probe (overrides `-r`) |
| `--dns-server <IP>`       | system  | Custom DNS server (`IP`, `IP:port` or `[IPv6]:port`) |
| `--dns-timeout <seconds>` | `2`     | DNS lookup timeout (`0` for infinite)                |

### HTTP(S)

| Flag          | Default | Description                                                         |
| ------------- | ------- | ------------------------------------------------------------------- |
| `--insecure`  |         | Skip TLS certificate checks for `https://` targets and proxies      |
| `--full-page` |         | Download the full HTTP(S) response body (linked assets not fetched) |

### Terminal output

| Flag                    | Default | Description                                                          |
| ----------------------- | ------- | -------------------------------------------------------------------- |
| `-v`                    |         | Show extra details for HTTP(S) (TLS, timings) and UDP (probe number) |
| `-D`                    |         | Show a timestamp on each probe                                       |
| `--show-source-address` |         | Show the source IP and port used for each probe                      |
| `--failures-only`       |         | Print only failed probes (successes are still counted)               |
| `--no-stats`            |         | Skip summary stats on exit (`Enter` still shows them)                |
| `--no-color`            |         | Disable colored output                                               |

### File and JSON output

| Flag                 | Default | Description                                                  |
| -------------------- | ------- | ------------------------------------------------------------ |
| `-j`                 |         | Output as JSON                                               |
| `--pretty`           |         | Pretty-print JSON (requires `-j` or `--json-url`)            |
| `--json-url <URL>`   |         | `POST` each JSON event to an HTTP server                     |
| `--csv <file>`       |         | Save probes to CSV (stats get a `_stats` suffix)             |
| `--csv-no-timestamp` |         | Omit date/time suffix from `--csv` filename                  |
| `--sqlite <file>`    |         | Save output to a sqlite3 database (not available on Windows) |

### Metrics

| Flag                         | Default  | Description                                                                    |
| ---------------------------- | -------- | ------------------------------------------------------------------------------ |
| `--otlp <URL>`               |          | Send metrics to an OTLP HTTP endpoint                                          |
| `--otlp-header <header>`     |          | Extra OTLP header as `"Name: value"` (or set `OTLP_HEADER`)                    |
| `--influxdb <URL>`           |          | Write metrics to an InfluxDB v2 or v3 server                                   |
| `--influxdb-org <org>`       |          | InfluxDB organization (required with `--influxdb`)                             |
| `--influxdb-bucket <bucket>` |          | InfluxDB bucket (required with `--influxdb`)                                   |
| `--influxdb-token <token>`   |          | InfluxDB API token (required with `--influxdb`; or set `INFLUXDB_TOKEN`)       |
| `--stats-interval <seconds>` | `10`     | How often to send summary stats to OTLP or InfluxDB                            |
| `--send-interval <seconds>`  | `5`      | Longest wait before sending to OTLP or InfluxDB, a full batch goes sooner      |
| `--max-unsent <n>`           | `10000`  | Max buffered results when the remote server is down (`--json-url`/OTLP/Influx) |
| `--source-label <name>`      | hostname | Machine name attached to JSON events and remote metrics                        |

> [!NOTE]
>
> - Statistics are sent along with a probe, so a long `-i` delays them.
> - `--max-unsent` takes up to about 5 MB of memory per `10,000` results. Raise it to cover longer outages, or the oldest results may be dropped.

### Listening

| Flag            | Default | Description                                                |
| --------------- | ------- | ---------------------------------------------------------- |
| `--udp-server`  |         | Listen and echo UDP datagrams back (no probing)            |
| `--json-server` |         | Listen and print incoming `--json-url` events (no probing) |

### General

| Flag                    | Default | Description                                             |
| ----------------------- | ------- | ------------------------------------------------------- |
| `-h`                    |         | Show help and exit                                      |
| `--version`             |         | Show version and exit                                   |
| `-u`                    |         | Check for updates and exit                              |
| `--completions <shell>` |         | Print completions (`bash`, `zsh`, `fish`, `powershell`) |

---

## Contributing

Pull requests and bug reports are welcome! Open issues: ![GitHub issues](https://img.shields.io/github/issues/pouriyajamshidi/tcping.svg).

See [CONTRIBUTING.md](CONTRIBUTING.md) for how to run checks, test against simulated packet loss/latency, and open a pull request.

## Help The Project

If tcping is useful to you, consider sharing it or supporting the project:

- Buy me a coffee: [![Buy Me A Coffee](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://www.buymeacoffee.com/pouriyajamshidi)
- GitHub Sponsors: [![Sponsor](https://img.shields.io/static/v1?label=Sponsor&message=%E2%9D%A4&logo=GitHub&color=%23fe8e86)](https://github.com/sponsors/pouriyajamshidi)

### Sponsors

Using tcping at work? [Sponsor at the company tier](https://github.com/sponsors/pouriyajamshidi) to have your company logo shown here.

## License

![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)
