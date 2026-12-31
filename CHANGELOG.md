# Changelog

## v3.0.0 - Unreleased (Work in progress)

- build (breaking): remove sqlite3 support from Windows binaries
- build (breaking): Go `1.27.5` is now the minimum version required to build tcping
- build: bump stale days before close from 7 to 14
- build: ensure to fail on any linting issues
- build: simplify container publish workflow
- build: general cleanups
- build: support more container architectures
- build: give the tests their own workflow instead of running them alongside the build
- build: pin the GitHub Actions we use to commit hashes instead of tags
- build (breaking): ship one binary per platform instead of a `static` and a `dynamic` one. Every build now sets `CGO_ENABLED=0`, so the archives lost their `-static` suffix: `tcping-linux-amd64-static.tar.gz` is now `tcping-linux-amd64.tar.gz`. tcping has no cgo code and resolves names with Go's own resolver, so the cgo build only tied the binary to the glibc it was built against
- build: keep the version number in one place, `internal/version/version.go`. The Makefile reads it from there for the Linux packages
- build: add a release workflow. Pushing a `v3.x.y` tag builds every artifact and publishes the GitHub release on its own, using that version's changelog section as the release notes and appending the checksums of every file
- build: push the container image from the release workflow, once `make check` and the tag checks have passed, so a tag that fails the release no longer pushes an image to Docker Hub and ghcr
- build: ship `.rpm`, `.apk` and Arch Linux packages next to the `.deb`, so Fedora, RHEL, Alpine and Arch users get the binary and the shell completions installed for them. All four are now built from one `nfpm.yaml` instead of the `.deb` being assembled by hand
- build: add a Homebrew tap workflow, so `brew install pouriyajamshidi/tap/tcping` picks up a new release without being updated by hand
- build: publish an apt, dnf and apk repository at <https://packages.thegraynode.io>, so Debian, Ubuntu, Fedora, RHEL and Alpine users add it once and then `apt install tcping`, `dnf install tcping` or `apk add tcping` like any other package, upgrades included. The metadata and the rpm packages are signed, the rpm on the release page included, `tools/build-linux-repo.sh` builds the tree and can be run by hand, and each release replaces only tcping's packages in it, so the same repository can hold other projects later
- build: add an AUR workflow, so `yay -S pj.tcping` picks up a new release without being updated by hand. The package is called `pj.tcping`, like on winget, because the plain `tcping` name on the AUR belongs to an unrelated project
- build: add a winget workflow, so `winget install pj.tcping` picks up a new release without running `wingetcreate` by hand
- build: ship a Nix flake, so `nix run github:pouriyajamshidi/tcping` works without installing anything. The version is read from `internal/version/version.go` like everywhere else, `make nix-update` refreshes the module hash after a dependency change, and a workflow builds the flake on every pull request so it cannot go stale unnoticed
- build: add `staticcheck`, and a single `make check` target that runs the formatting and `go fix` checks, `go vet`, revive, staticcheck and the tests, which is what the workflows run too. The linters, `go vet` and the `go fix` check run once more as if on Windows, so the files only built there are checked as well. It only reports: `make format` and `make fix` are what rewrite your files, so a pull request that skipped them cannot go green
- improvement: make print statistics (when the **Enter** key is pressed) snappy. No more waiting when using high probe intervals
- improvement: when the `-I` flag is used, `--show-source-address` shows the source IP address on probe **failures** too. The port is left out, since a probe that never connected has none to report
- improvement (breaking): the summary uses shorter words and lines its values up in one column. The received count is no longer printed twice, `packet loss` now reads `failed`, since we count probes and not packets, and each IP address the hostname changed to is listed once instead of as `from` and `to` pairs, under a line with how many changes there were
- improvement: the summary now counts the separate down periods of the run, as in `44 in 36 outages`, so a total downtime larger than the longest downtime explains itself. The JSON, CSV, SQLite, InfluxDB and OTLP outputs carry it too
- improvement: refuse more than one output destination (`-j`/`--json-url`, `--sqlite`, `--csv`, `--otlp`, `--influxdb`) instead of silently using only one of them
- improvement: a second **Ctrl+C** quits right away instead of waiting for the final statistics to be printed or sent
- improvement: the OTLP, InfluxDB and `--json-url` outputs send from the background, so a slow endpoint no longer slows the probing down. OTLP and InfluxDB send in batches, as soon as 1,000 metrics or lines are waiting and at the latest every 5 seconds, or as often as `--send-interval` says, while `--json-url` still sends each event as it happens, one per request. A send that could not reach the endpoint, or got a 5xx or 429 back, is tried again at the next interval, or with the next event for `--json-url`. Up to 10,000 results are kept meanwhile, or as many as `--max-unsent` says, the oldest are dropped past that and the drop is reported, and whatever is still waiting is sent on exit
- improvement (breaking): exit with `1` when no probe succeeded, like `ping` does, so `tcping -c 1 example.com 443 && echo up` only says up when the target answered. It used to exit with `0` whatever happened
- improvement: refuse a third positional argument instead of ignoring it, so `tcping example.com 443 444` no longer quietly probes port 443. A port given twice, as in `tcping example.com:443 80`, is refused too instead of ending in "Could not resolve", and `tcping [::1] 80` now works
- improvement: an IPv6 address without brackets in a URL, as in `tcping udp://::1 18081`, gets an error that says it needs them, instead of "Could not resolve" or a bare "invalid URL". `tcp://::1:53` and `udp://::1:53` are now refused too, since the `53` could be part of the address. An address given to `--proxy`, `--json-url`, `--otlp` or `--influxdb` gets the same error. `tcping ::1:18081` says that the brackets are missing too, instead of printing the whole usage, and `tcp://[fe80::1%eth0]` says that a URL needs `%25` there
- fix: `-r` looks the hostname up again after every `<n>` failures in a row, as its help says. With `-r 3`, a long outage used to retry after failure 3, 4, 5 and every one after that, printing `Retrying to resolve` each time
- fix: **Ctrl+C** during a hostname lookup, under `-r` or `--resolve-every-probe`, stops right away. It used to wait for the DNS timeout, and then print the lookup as failed
- fix: the last probe of a `-c` run no longer looks the hostname up again under `-r`, since no probe is left to use the answer
- fix: on a hostname with both IPv4 and IPv6 addresses, tcping picks one at random from the family this machine can reach first, instead of from all of them. On a machine without IPv6, `tcping google.com 443` used to fail about one run in three, and `-r` or `--resolve-every-probe` could switch a working run to IPv6. With `-I`, the family of the interface's address wins
- fix: with `--resolve-every-probe`, the CSV and sqlite3 outputs no longer print a `Resolved in` line on the terminal for every probe. The lookup time goes into the probe's row instead, in a new `Resolved In(ms)` CSV column, written only with that flag, and a new `resolved_in_ms` sqlite3 column, the same way the terminal output puts it on the probe line
- improvement (breaking): with `--resolve-every-probe`, the JSON output puts the lookup time on the `probe` event, in a new `nameResolutionDurationMs` field, instead of in a `nameResolution` event before each probe. That event is now only for the lookups made by `-r`. With `--failures-only`, the JSON, OTLP and InfluxDB outputs no longer send the lookup time of the successful probes they leave out
- fix: with `--resolve-every-probe`, the lookup before each probe no longer counts as a hostname retry. The hostname retry count in the summary, and the hostname retries on the dashboards, used to be just the number of probes
- fix: the sqlite3 statistics table now holds only the latest statistics, the way the CSV statistics file is written over. Each **Enter** press used to add a row to it, and the exit another
- improvement: a failed probe says why. The terminal adds it to the line when `No reply` alone would hide it, e.g. `(certificate expired, --insecure skips this check)`, `(network unreachable)` or `(page download failed: timed out)`, while a timeout, a refusal or an HTTP status reads as before. The JSON `probe` event gained a `reason` field, CSV a `Failure Reason` column, sqlite3 a `failure_reason` column and InfluxDB a `reason` field, all of which carry timeouts and refusals too. An expired certificate used to look the same as a dead host
- improvement: a probe that cannot reach the proxy says so, as in `(could not connect to the proxy: connection refused)`. It used to be a bare `No reply` from the target, which made the target look down. An HTTP(S) probe also says when it was the proxy that turned it away, as in `(the proxy answered 407 Proxy Authentication Required)`. A proxy that hangs up without an answer shows as `(the proxy closed the connection)` instead of `(EOF)`
- improvement: a hostname lookup that fails after startup, under `--resolve-every-probe` or `-r`, is counted instead of only printed. The summary adds the count to the `name resolution` line when there were any, as in `1 lookup failed`, the JSON statistics gained a `hostnameResolveFailures` field, CSV a `Hostname Resolve Failures` row, sqlite3 a `hostname_resolve_failures` column, InfluxDB a `hostname_resolution_failures` field and OTLP a `tcping_hostname_resolution_failures_total` counter, and both dashboards show it as failed lookups in The run so far and as a Failed lookups graph in the Name resolution row. tcping keeps probing the last address it had, as before
- improvement: refuse a timeout or an interval of more than one day (86400 seconds), with an error that says so. `-t 10000000000` used to say `No reply` for an open port, and a huge `-i` was refused for not being "more than 0 seconds"
- fix: `total_packet_loss_percent` in the sqlite3 output is rounded to two decimals, like in the other outputs that sum up a run, so 2 failed probes out of 6 give `33.33` instead of `33.3333358764648`
- improvement: a target with a scheme tcping does not support, as in `tcping ftp://example.com:21`, gets an error that names the scheme and lists the ones that work, instead of one about a missing or invalid port
- improvement: the JSON `probe` event gained a `protocol` field, like the `start` and `statistics` events have. A failed HTTP probe used to look the same as a failed TCP probe to the same host and port, so the two could not be told apart when the events of several runs landed in one place
- refactor: drop `TimeFormat` constants in favor of stdlib's `time.DateTime`
- refactor: drop `HourFormat` constants in favor of stdlib's `time.TimeOnly`
- templates: improve pull and bug report templates
- docs: we have a new logo thanks to Gemini!
- docs: add a one-line install command for Linux and a guide for the shell completions to the README
- refactor: modernize with `go fix`
- dependencies: replace `github.com/google/go-github` with Go's built-in HTTP library
- dependencies: drop `github.com/gookit/color` in favor of a small ANSI helper of our own
- dependencies: drop `github.com/stretchr/testify`. The tests now use the standard library only
- dependencies: bump `modernc.org/libc` and `modernc.org/sqlite`
- docs: grammar fix in the README.md thanks to @taiman724
- project structure: move Artwork and Images folders to the docs folder
- project structure: split the single-file program into packages - `config`, `dns`, `nic`, `probe`, `printers`, `stats`, `version` and, for what is not meant to be imported, `internal/app`, `internal/cli` and `internal/server`
- refactor (breaking): the module path is now `github.com/pouriyajamshidi/tcping/v3`, so `go install` needs the new path: `go install github.com/pouriyajamshidi/tcping/v3@latest`
- refactor (breaking): rewrite the JSON output events - each event now carries a minimal, consistent payload (`start`, `probe`, `retry`, `nameResolution`, `statistics`, `error`) instead of one large struct with inconsistent field names; the `info` event type is removed
- feat: every JSON event can carry a `source` field naming the machine that probed, next to its `type`. It is set with `--source-label`, and defaults to the machine's hostname when the events are being sent elsewhere with `--json-url`, so a plain `-j` run does not put the hostname in output that never left the machine
- refactor (breaking): rewrite the sqlite3 schema - drop the generic `type` column and rename `success` to `reachable` and `time` to `latency`
- refactor (breaking): rename the CSV `Status` column to `Reachable` (values are now lowercase `true`/`false` instead of `Reply`/`No Reply`) and the stats file's `Metric` column to `Statistic`
- refactor (breaking): `-v` now turns on verbose output for HTTP(S) probes; the version is printed with `--version` instead
- refactor (breaking): rename `--show-failures-only` to `--failures-only`
- refactor (breaking): rename `--db` to `--sqlite`, so the flag names its database like `--csv`, `--otlp` and `--influxdb` do
- refactor (breaking): rename `printers.DatabasePrinter` to `printers.SQLitePrinter`, so the printer names its database like the CSV, OTLP and InfluxDB ones do. Its errors now start with `SQLite Error:` instead of `Database Error:`
- refactor (breaking): remove the `--non-interactive` flag. tcping now works out on its own whether it is attached to a terminal and in the foreground, so running it under `nohup` or `disown` needs no flag
- fix: a failed name lookup is no longer printed as an error of the output it was sent to, such as `InfluxDB Error: lookup example.com: i/o timeout`. The `InfluxDB Error:`, `OTLP Error:`, `CSV Error:` and `SQLite Error:` prefixes are now only put on errors that come from that output itself
- fix: durations such as the uptime and downtime pick singular or plural for each part and leave out the zero parts. They used to read `2 minutes 1 seconds` and `2 hours 0 minutes 0 seconds`, and now read `2 minutes 1 second` and `2 hours`
- fix: CSV probe rows no longer duplicate the RTT and connection-count values when `--show-source-address` is used
- fix: fix a bug that showed downtime as uptime
- fix: fix incorrect timestamp handling in the JSON printer
- fix: `--failures-only` was ignored and successful probes were printed anyway
- fix: an IPv6 address carrying a zone, e.g. `fe80::1%eth0`, no longer comes out mangled in the colored output
- fix: `--sqlite` no longer panics on Windows. It now says that sqlite3 output is not available there
- fix: fix a data race between the probe loop and the **Enter** key handler
- fix: `-I` no longer binds name resolution to the interface's address when the DNS server is a loopback address, e.g. systemd-resolved's `127.0.0.53`. The kernel cannot route such a packet, so every lookup used to time out
- feat: add HTTP(S) probing by giving a URL as the target, e.g. `tcping https://example.com/health`, with `-v` to show the HTTP and TLS details of every probe and `--insecure` to skip certificate verification. An HTTP(S) probe waits 3 seconds for an answer unless `-t` is given, as it has to connect, do the TLS handshake and wait for the server within that time, where 1 second is often too short
- feat: add `--full-page` flag to download the whole page of an HTTP(S) target, so the time covers the full download instead of stopping at the server's answer. `-v` then also shows how long the download took and how big the page was, and the CSV, sqlite3, JSON, InfluxDB and OTLP outputs and both Grafana dashboards carry them too. The images, scripts and other files the page links to are not fetched
- feat: TCP and HTTP(S) probes can go through a proxy, given with the new `--proxy` flag. `http://`, `https://`, `socks5://` and `socks5h://` proxies work, with an optional login in the URL. A proxy that needs no login still works when the URL has one. A TCP probe asks the proxy to connect to the target and succeeds when the proxy says it did. The `HTTPS_PROXY`, `HTTP_PROXY` and `NO_PROXY` environment variables are not read, so a probe only goes through a proxy when asked to. The proxy connects to the target's hostname on its own, and the first line of the run names the proxy, since the connect time and the source address are then those of the connection to the proxy. tcping does not look the target's hostname up then, so no address is shown for it, `-r` and `--resolve-every-probe` are refused, and `-4`, `-6` and `--dns-server` apply to the proxy's own hostname. `--insecure` skips the check of an `https://` proxy's certificate too
- feat: add UDP probing by giving a `udp://` target, e.g. `tcping udp://example.com 53`. UDP has no handshake, so a probe only counts as successful when the other end answers it. Every probe carries its own number as the payload and `-v` shows whether the reply carried it back, which tells a lost probe apart from a silent port
- feat: accept a `tcp://` target too, e.g. `tcping tcp://example.com 443`, so every protocol can be named the same way. It is the same TCP probe you get with no scheme at all
- feat: add `--udp-server` flag to listen on the given host and port and echo every UDP datagram back to its sender, so a UDP probe pointed at that machine has something to answer it
- feat: CSV output filenames now get a date/time suffix by default; add `--csv-no-timestamp` to reuse the same file across runs instead
- feat: add `--resolve-every-probe` flag to resolve the target's hostname before every probe instead of only at startup or on retry (`-r`)
- feat: add `--dns-timeout` flag to configure the DNS resolution timeout; also fixes a bug where it was silently ignored and the 2-second default was always used regardless of what was configured
- feat: show how long hostname resolution took - at startup, on every retry-resolve, and for each address under `IP changes` in the summary
- feat: report the standard deviation of the latency (`stddev`) alongside the minimum, average and maximum, the same way `ping` does. It is carried by every printer: the summary line, the JSON `latencyStdDev` field, the CSV `Latency StdDev` row, the sqlite3 `latency_stddev` column, Alloy's `tcping_rtt_milliseconds{stat="stddev"}` and InfluxDB's `rtt_stddev_ms`
- feat: add `--otlp` flag to send the results as metrics to an OTLP HTTP endpoint, such as [Grafana Alloy](https://grafana.com/docs/alloy/latest/) or the OpenTelemetry Collector, instead of printing them, along with `--stats-interval` to control how often the statistics are sent and `--otlp-header` (or the `OTLP_HEADER` environment variable) to send a token to hosted backends
- feat: add `--influxdb` flag to write the results to an InfluxDB v2 or v3 server as line protocol, along with `--influxdb-org`, `--influxdb-bucket` and `--influxdb-token`. The API token can also be given in the `INFLUXDB_TOKEN` environment variable
- feat: add `--json-url` flag to send the JSON output to an HTTP server instead of printing it, one `POST` per event, e.g. `--json-url http://localhost:8000/tcping`. The events and their fields are the ones `-j` prints, and a server that is down or rejecting them does not stop the probing
- feat: add `--json-server` flag to listen on the given host and port and print every JSON event posted to it instead of probing, so the machine collecting a `--json-url` stream needs nothing written for it. The events go to standard output and everything else to standard error, so the output can be redirected into a file of nothing but events
- feat: add `--source-label` flag to name the machine in the JSON events and in the metrics sent to Alloy and InfluxDB, so that several machines probing the same target do not all write to the same series and a collector can tell their events apart. It defaults to the machine's hostname whenever the results are sent elsewhere, and shows up as the `source` field, label or tag
- fix: the resolved IP no longer identifies the series in the Alloy and InfluxDB output. A hostname that resolved to a different address mid-run (`-r` or `--resolve-every-probe`) used to leave the old series behind and start a new one, which broke graphs into pieces and made the counters add up wrong. Alloy now sends the address as its own `tcping_target_address` metric and InfluxDB writes it as an `ip` field instead of a tag
- feat: the Alloy and InfluxDB statistics now carry the whole summary the terminal prints, not just the packet loss and the latency: the total uptime and downtime, the longest streak of each with the times it ran from and to, when the last successful and unsuccessful probes landed, the hostname retry and address change counts, and when the run started, how long it has been going and when it ended. Times are sent as milliseconds since the epoch
- docs: the **Resolved address** panel on both dashboards shows when the hostname was last looked up and how long that took, and sits under the **Name resolution time** graph at full width so the extra columns fit. The Prometheus one also sorts its rows by source, target and port, the way the InfluxDB one already did. The two columns show a dash for a hostname that was not looked up again after startup within the time range, since the lookup at startup is not sent
- docs: Grafana in `docs/observability` lets visitors who skip the login only look, since Grafana 13 no longer supports making them admins. Sign in as `admin` to edit a panel
- docs: the **Latency min / average / max / stddev** panel puts the max on a right-hand axis, and **Total uptime and downtime** the downtime. The max covers the whole run and the uptime runs to hours, so on one scale they flattened the other lines
- docs: the **Length of each uptime and downtime streak** panel on both dashboards draws its points on their own instead of joining them with lines. A point is only written when a streak ends, so the lines drew a slow rise and drop that never happened
- docs: the **Round trip time**, **Name resolution time** and **HTTP timings** panels on both dashboards show the slowest probe of each point instead of the average, so a spike no longer disappears on a long time range
- docs: the **Probe result** panel on the InfluxDB dashboard shows no reply where no probes came in at all, as when the machine running tcping lost power, instead of stretching the last result over the hole. A hole counts when it is more than 3 seconds longer than the run's usual time between probes, and a point in which tcping started always counts, so a short power cut still shows on a long time range
- docs: the **Probe result** and **UDP reply echoed and port unreachable** panels on both dashboards name what they show in the tooltip, `reply` and `no reply` or `yes` and `no`, instead of `1+` and `< 1`. Their thresholds were overriding the value names, which also drew a UDP `no` in red instead of gray
- docs: the line graphs on the InfluxDB dashboard break where no data came in, instead of drawing a straight line across the hole. **Round trip time** also breaks over a stretch of failed probes, since those have no round trip time to show
- docs: the Prometheus dashboard shows holes in the data too, set by a new **Max gap** dropdown that defaults to 5 seconds: **Probe result** shows no reply once a run has sent nothing for longer than that, and in any point in which tcping started, and the graphs break there instead of joining anything under 5 minutes. The graphs fed by the run summary wait at least 30 seconds
- docs: the Grafana dashboard in `docs/observability` now has a panel for everything tcping sends, on both the InfluxDB and the Prometheus side, and keys every series on the source, protocol, target **and port**, so the same host probed on two ports no longer collapses onto one line
- fix: the container image can probe `https://` targets again. It is built `FROM scratch`, which carries no root certificates, so every HTTPS probe failed the certificate check and only `--insecure` got a reply. The CA bundle is now copied into the image
- docs: `docs/observability` now runs tcping itself. The Compose stack starts nine tcping containers alongside Alloy, Prometheus, InfluxDB and Grafana, covering TCP, HTTP(S) and UDP from two source labels and sending every run to both backends, with one of them acting as the `--udp-server` the UDP probes talk to. The graphs therefore have something in them as soon as the stack is up
- docs: split the Grafana dashboard in `docs/observability` into `tcping (InfluxDB)` and `tcping (Alloy)`, holding the same panels in the same places and linking to each other, instead of one dashboard with the Prometheus copies buried in a trailing row. Flux and PromQL cannot share a panel, so which dashboard to open is simply which way the run was sent. Each dashboard's **Source** dropdown now reads from its own data source, so an Alloy-only run is no longer missing from the list
- docs: make the dashboards readable with several runs on them: the probe result and the UDP reply panels are drawn as state timelines rather than piling stepped lines into one block of colour, the tables no longer cut off their last column, the certificate panel says `83 days` instead of `11.9 weeks`, and the legends name the two ends of a streak, the two probe counters and the four latency stats apart
- docs: both dashboards in `docs/observability` now read their data source from a **Data source** dropdown and the InfluxDB one its bucket from a `bucket` variable, instead of naming the playground's own. Importing either into an existing Grafana is now a paste and a click, with no JSON to edit, and the same file is still what the stack provisions
- docs: add a demo GIF for streaming the JSON output to a collector. It and the UDP one now stack their two panes instead of placing them side by side
- docs: add demo GIFs for `--failures-only`, and for `--no-color` and `--no-stats` together. The failures one stops the UDP server halfway through the run, so it shows the silence while the probes are being answered and the summary still counting the probes that were never printed. The plain one presses the **Enter** key mid-run, which is the only place the statistics-on-demand behaviour is shown
- build: `make gifs` only re-records the tapes that changed. The binary it records with is a phony target, which used to mark every GIF out of date, so a single tape edit re-recorded all of them. Use `make gifs -B` to force the lot after an output change
- docs: size the demo GIFs to the output they record rather than to the screen. GitHub scales them down to the width of the README, so every column that was not needed was making the text smaller: the JSON one was 110 columns wide for output that needs 61, and the HTTP verbose and certificate ones 138 for output that needs 100. The source interface demo also now forces IPv4, so its probe lines stop wrapping and the machine's public IPv6 address does not end up in the README
- docs: split the `docs/observability` Compose stack into one file per way of sending: `compose.prometheus.yml` (OTLP straight to Prometheus, no Alloy or collector needed), `compose.alloy.yml`, `compose.otelcol.yml` and `compose.influxdb.yml`. Each starts on its own, and any of them can be started together with several `-f` flags to compare them. The `tcping (Alloy)` dashboard is now `tcping (Prometheus)`, since all three OTLP paths land there with the same names and labels
- docs: add `docs/observability`, a Docker Compose stack with Alloy, Prometheus, InfluxDB and Grafana that can be started in one command to try the `--otlp` and `--influxdb` output without setting a server up first
- tools: add `tools/netcond.sh` to apply latency, packet loss or a full block toward a single destination, so tcping can be tested against a bad network without waiting for one. A destination written as `host:port` only touches TCP and UDP traffic to that port, so it can be used on loopback without cutting off everything else there
- improvement: `-I` now keeps working correctly when the interface has both an IPv4 and an IPv6 address and the target's resolved address family changes mid-run
- improvement: DNS resolution is now sourced from `-I`'s interface too, matching what probes already did
- refactor (breaking): how long the target had been up, or down, is now part of the probe that ended it, on every printer, instead of a report of its own. The terminal prints `(after 4 seconds of uptime)` on the failure that ends an uptime and `(after 3 seconds of downtime)` on the reply that ends an outage; the JSON `probe` event gained `endedUptime` and `endedDowntime` and lost the `uptimeDuration` and `downtimeDuration` events; CSV gained the `Ended Uptime` and `Ended Downtime` columns and sqlite3 the `ended_uptime` and `ended_downtime` columns; Alloy and InfluxDB send `tcping_last_uptime_seconds`/`tcping_last_downtime_seconds` and `tcping_uptime`/`tcping_downtime` under the same names as before, along with the probe. `probe.Printer` loses `PrintUpTimeDuration` and `PrintDownTimeDuration`, which had come to mean something different in every printer - nothing at all in two of them. The old separate report also repeated a period from an earlier cycle, so a recovery could claim an uptime that had ended minutes ago
- refactor (breaking): `--failures-only` now really means failures only. The probe that ends an outage is a successful one, so it is no longer reported, and neither is the length of the outage
- improvement: probing now starts immediately instead of waiting for the first interval to elapse
- improvement: `-i`, `-t` and `--dns-timeout` are no longer floored to whole milliseconds, so sub-millisecond values work as given
- fix: hostname retry-resolve (`-r`) now actually changes the address being probed instead of only updating what's displayed
- fix: the summary's `duration` now always matches the `started` and `ended` timestamps instead of silently drifting from them
- fix: the run duration no longer starts over after 24 hours. A 25 hour run used to report `01:00:00` and now reports `25:00:00`, in the terminal, JSON, CSV and SQLite outputs alike
- fix: `--dns-server` now refuses anything that is not an IP address with an optional port, such as `dns.google` or `[2606:4700:4700::1111]` without a port, instead of silently using the system DNS
- fix: the update check no longer tells someone on a release candidate, such as `3.0.0-rc1`, that they have the latest version once `3.0.0` is out
- fix: pressing **Enter** during a `--csv` run no longer adds another statistics block to the `_stats.csv` file. The file is written over each time, so it only ever holds the newest statistics
- fix: `--csv` keeps writing after a failed write. When the disk filled up and was freed later, every row until the restart was still lost. Now the next rows and the statistics are written again, and a row that only partly fit on the full disk is not left in the file
- fix: the "option requires a value" message, printer setup failures and update check errors now go to stderr instead of stdout
- fix: `-h` now prints the flags on stdout and exits with status 0, so `tcping -h | less` works. A wrong command line gets the error and a pointer to `-h` on stderr and a failing status, instead of the whole help, which pushed the error off the screen
- fix: `--csv` no longer turns the spaces in the path it is given into underscores, which pointed it at a folder that does not exist. Only the date and time it adds to the name get underscores
- fix: a negative `-t` or `--dns-timeout`, such as `-t=-1`, is refused instead of failing every probe or lookup right away
- fix: the error printed when the OTLP endpoint, InfluxDB or the `--json-url` server cannot be reached names the address once instead of twice
- feat: add `--no-stats` flag to skip printing the statistics when the program exits. Pressing the **Enter** key still shows them
- refactor: simplify RTT min/avg/max tracking into a running calculation instead of storing every sample
- refactor: consolidate uptime/downtime tracking and remove duplicated/unused `Statistics` fields
- fix: the summary printed mid-run with the **Enter** key now counts the uptime or downtime the run is in the middle of, and works its duration out from the current time. It used to report `total uptime: 0 seconds` on a run that had never failed, and always printed `00:12:43` as the duration because it had no end time to subtract from yet. The statistics sent to Alloy and InfluxDB on `--stats-interval` were missing the same period
- test: add run-level tests that replay a whole run through the real prober and printer and check the terminal transcript it produced, so a line that is correct on its own but wrong for the run it appeared in is caught
- fix: `--no-color` now says the same as the colored output in the summary. It printed `total uptime:` unaligned with `total downtime:` below it, and left the colon off `retried to resolve hostname`
- feat: add shell completions for `bash`, `zsh`, `fish` and `PowerShell`, which tcping prints with `--completions <shell>`, e.g. `tcping --completions fish > ~/.config/fish/completions/tcping.fish`. They complete the flags, the interface names for `-I` and the file names for `--csv` and `--sqlite`. Windows PowerShell 5.1 only completes the `--` flags, so single-dash flags like `-i` need PowerShell 7. The Linux packages, Homebrew, the AUR package and the Nix flake install them for you
- feat: `--help` and `--version` now show the author and the repository
- improvement: `--help` lists the flags in groups, such as Probing and Name resolution, instead of from A to Z, and shows which of them take a value, as in `--csv <file>`. It also says that only one output can be used, what the exit status means and that **Enter** shows the statistics

## v2.8.0 - 2026-05-11

- feat: add a _non-interactive_ mode through `--non-interactive` flag so that tcping can run in the background using `nohup` or `disown`
- feat: add support for `host:port` format in command arguments in [362](https://github.com/pouriyajamshidi/tcping/pull/362) thanks to @bingoohuang
- fix: omit printing the IP address twice when the given target is an IP address itself
- fix: add missing comma separator in no-color statistics output in [376](https://github.com/pouriyajamshidi/tcping/issues/376) thanks to @clarabennettdev
- fix: version typo resulting in erroneous update message raised in [313](https://github.com/pouriyajamshidi/tcping/issues/313)
- build: bump Golang base image to `1.26.3-alpine3.23`
- documents: fix typo in the Chinese README in [386](https://github.com/pouriyajamshidi/tcping/pull/386) thanks to @peeweep
- documents: clarify the difference between static and dynamic binaries in README raised in [357](https://github.com/pouriyajamshidi/tcping/issues/357)

## v2.7.1 - 2025-01-26

- release: add tcping to [WinGet](https://learn.microsoft.com/en-us/windows/package-manager/winget) [#113](https://github.com/pouriyajamshidi/tcping/issues/113)
- bug: fix name resolution in static builds with `-4` flag causing name resolution failures due to _IPv4-mapped IPv6 addresses_
- CI: apply **Revive** suggestions
- CI: add **Revive** to CI
- CI: add **Revive** config
- documents: revamp and simplify the README file
- documents: update the Chinese translation thanks to @edwinjhlee

## v2.7.0 - 2025-01-18

- new feature: implement **csv** output through `--csv <filename>` flag [#254](https://github.com/pouriyajamshidi/tcping/pull/254) thanks to @Ilhan-Personal
- new feature: implement plain (color-less) output through `--no-color` flag [#253](https://github.com/pouriyajamshidi/tcping/issues/253)
- new feature: implement display of source IP address and port used to create TCP connections through `--show-source-address` flag [#249](https://github.com/pouriyajamshidi/tcping/issues/249)
- refactor: rename `planePrinter` to `colorPrinter` to match the actual functionality of the function
- refactor: rename `localAddr` to `sourceAddr` throughout the code-base for better clarity
- refactor: complete rewrite of the **Makefile** thanks to @cyqsimon
- refactor: add containerization section in the **Makefile** thanks to @cyqsimon
- fix: crash on database writes when hostname includes a hyphen thanks to @pro0o
- documents: add Chinese translation thanks to @edwinjhlee
- documents: add link to [X CMD](https://x-cmd.com/pkg/tcping) thanks to @edwinjhlee
- tests: add new tests for `printProbeSuccess` and `printProbeFail` thanks to @basil-gray
- tests: add tests for `show-local-address` flag
- dependencies:
  - crypto v0.28.0 => v0.32.0
  - exp v0.0.0-20241004190924-225e2abe05e6 => v0.0.0-20250106191152-7588d65b2ba8
  - sys v0.26.0 => v0.29.0
  - modernc.org/libc v1.61.6 => v1.61.8
  - modernc.org/memory v1.8.0 => v1.8.2
  - modernc.org/sqlite v1.34.4 => v1.34.5

## v2.6.0 - 2024-10-05

- new feature: add `-D` flag to display date and time in probe output by @SYSHIL
- new feature: add `-h` flag to show available flags by @karimalzalek
- fix: display `second` instead of `seconds` on probe failures that convert to a value more than 1 and less than 1.1 second
- refactor: Makefile: Split build section into smaller, distinct targets by @iskiy

## v2.5.0 - 2024-01-13

- new feature: add `-show-failures-only` flag to omit printing successful probes
- new feature: re-add **static** Linux binary. Thanks to @daniql
- new feature: add support for Linux `arm64` in Makefile. Thanks to @ChrisClarke246
- fix: extra precision for seconds calculation when the value is under a second. Thanks to @daniql
- refactor: migrate to a pure-Go `sqlite` package. Thanks to @wizsk
- refactor: user flag handlers
- cleanup: user input functions. Thanks to @friday963
- chore: fix typos

## v2.4.0 - 2023-09-10

- new feature: add `-i` to specify the interval between sending probes. Thanks to @luca-patrignani
- new feature: add `-I` to specify the source interface to use for sending probes. Thanks to @wizsk
- new feature: add `-t` to specify a custom timeout for probes. Thanks to @luca-patrignani
- new feature: add `--db` to specify the path and file name to store tcping output to sqlite database. e.g. `--db /tmp/tcping.db`. Thanks to @wizsk
- fix: add `rtt` to JSON output
- fix: CI warning thanks to @wizsk
- refactor: remove unnecessary custom types
- refactor: memory align `structs`
- refactor: Debian packaging instructions

## v2.0.0 - 2023-08-05

- new feature: add `-c` or count flag to exit **TCPING** after a certain amount of probes specified by user thanks to @ravsii
- new feature: add **BSD** support
- new feature: add **Debian** package to make **TCPING** `apt installable`
- fix: packet loss `NaN` when program terminated too quickly thanks to @ravsii
- fix: random IP address selector index out of range bug
- fix: display format of IPv4 embedded in IPv6 addresses
- fix: time report bug. Everything is now accurate
- fix: Enter key detection for Windows machines
- refactor: complete overhaul of time calculation. **TCPING** now is hack-free when it comes to time handling thanks to @ravsii
- refactor: memory align `structs`
- refactor: improve code readability
- refactor: refactor `stats struct` and extract user input to a separate `struct`
- refactor: Enter key detection logic
- refactor: name resolution handling. The maximum allowed time to wait for DNS response is now 2 seconds
- refactor: and unify exit points thanks to @ravsii
- tests: add more test special thanks to @ravsii
- enhancement: add dependabot
- docs: improve documentation

## v1.22.1 - 2023-5-14

- new feature: implement JSON output thanks to @ravsii
- new feature: implement JSON output [prettifier](https://github.com/pouriyajamshidi/tcping/raw/master/Images/gifs/tcping_json_pretty.gif) thanks to @ravsii
- fix IP version selection bug when `-4` or `-6` flags are passed

## v1.21.2 - 2023-5-8

- make `stats` struct fields' names uniform
- add `|` separator to summary report for better visibility

## v1.21.1 - 2023-5-8

- fix retry resolve logic

## v1.21.0 - 2023-5-7

- add option to enforce the use of IPv4 `-4` or IPv6 `-6` addresses only
- instead of always picking the first, randomly pick an address from the list of resolved IP addresses

## v1.20.0 - 2023-4-22

- add hostname, IP and port number to summary output

## v1.19.2 - 2023-4-7

- display stats even if all the probes had failed update version
- update version
- incorporate sha256sum into Makefile

## v1.19.1 - 2023-3-4

- close `TCP` connections faster to lessen the resource utilization on target

## v1.19.0 - 2023-2-26

- implement sub-millisecond timing report to make it suitable for Data center and Cloud environments
- refactor `tcping` function and simplify it
- fix downtime report miscalculation
- fix picking of go version
- improve build process
- changed `ipAddress` type from string to `netip.Addr` thanks @segfault99
- fix `statsprinter` formats thanks @segfault99
- upgrade actions thanks @wutingfeng
- fix undeclared `statsPrinter` warning
- fix code scanning alert - Incorrect conversion between integer types #43
- add `stale` workflow
- add new logo
- add Linux brew section
- add docker demo recording
- restructure README file
- update dependencies and bump Go version
- improve Makefile
- fix tag detection on Actions workflow
- add `Go` version to `CodeQL`
- add `downloads` badge
- improve checkUpdate message
- fix go install guide
- fix bug report template
- create SECURITY.md
- improve pull request template
- improve stale workflow

## v1.12.0 - 2022-7-10

- add preliminary JSON output support thanks @icemint0828 for collaboration
- add Docker container images on Docker Hub and GitHub container registry
- add and optimize GitHub workflows
- small refactoring and cleanups
- add -v flag to show version
- improve code readability
- add logo thanks @code-hyker

## v1.9.0 - 2022-5-29

- Add `-r` flag to retry resolving the hostname after a certain amount of probe failures (thanks to @icemint0828)
- Show statistics if the RTT is less than 1ms (thanks to @icemint0828)
- Show longest uptime similar to longest downtime (thanks to @icemint0828)
- Improve time calculation and display time in reports (thanks to @icemint0828)
- Add initial test cases (thanks to @icemint0828)
- General refactoring, fixes and decrease of resource utilization
- Update dependencies
- Update `Makefile` to include `go fmt` command in `build`
- Update `Makefile` to include `go test` command in `build`

## v1.4.4 - 2022-2-26

- Improve time constants for better readability

## v1.4.3 - 2022-2-21

- Revert successful reply text color

## v1.4.2 - 2022-2-20

- Memory alignment for rttResults struct

## v1.4.1 - 2022-2-20

- Make hour format a constant

## v1.4.0 - 2022-2-19

- Remove sort function to increase performance
- General refactoring to make the code more readable

## v1.3.0 - 2022-2-9

- Fix longest downtime bug

## v1.2.0 - 2022-2-6

- Improve memory alignment
- Add display of longest downtime
- Add display of runtime duration
- Add display of last successful and unsuccessful probes
- General improvements and cleanup
