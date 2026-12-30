package printers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/internal/version"

	"github.com/pouriyajamshidi/tcping/v3/stats"
)

const (
	// Writes go out in the background, so a slow one does not hold up the
	// probing. This only has to outlast an InfluxDB that holds every write
	// until its next fsync, as one set up with INFLUXD_STORAGE_WAL_FSYNC_DELAY
	// to spare an SD card does.
	influxDBTimeout = 15 * time.Second

	// Used when the caller did not ask for an interval. One write every few
	// seconds instead of one per probe is far less work for InfluxDB, and
	// lets it hold a write until its next fsync without slowing the probing
	// down.
	defaultInfluxDBSendInterval = 5 * time.Second

	// The most lines a single write carries, so lines that piled up while
	// InfluxDB was down go out in writes of a sane size once it is back. When
	// this many are waiting, they are written without waiting for the
	// interval.
	influxDBBatchSize = 1000

	influxDBWritePath = "/api/v2/write"

	// Used when the caller did not ask for an interval, so a zero value
	// does not end up meaning "send the summary with every probe".
	defaultInfluxDBStatsInterval = 10 * time.Second
)

// A comma, a space and an equals sign are what separate the parts of a line,
// so a tag value holding one has to escape it. Only the hostname is likely
// to, and it comes straight from the command line.
var influxDBEscaper = strings.NewReplacer(",", `\,`, " ", `\ `, "=", `\=`)

// A string field sits between double quotes, so a quote or a backslash
// inside it has to be escaped. That is all line protocol wants there.
var influxDBStringEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

// InfluxDBPrinter sends probe results to InfluxDB as line protocol instead
// of printing them, so a run shows up as a graph rather than as lines of
// text. Line protocol is plain text and the write API is a plain POST, so
// there is nothing here that needs a client library.
//
// The lines are not written as each probe ends. They wait in a sendQueue,
// which writes them in batches from a goroutine of its own: every few seconds,
// or as soon as a batch is full.
type InfluxDBPrinter struct {
	client   *http.Client
	endpoint string
	token    string
	queue    *sendQueue[string]
	// When the run summary was last written. Zero, so the first probe
	// carries one.
	lastStats time.Time
	// How often the run summary rides along with a probe. Without it the
	// summary would only be written when you press Enter or when tcping
	// exits, which never happens on a long run that no one is watching.
	statsInterval time.Duration
	// Names the machine we are probing from, so that several machines
	// writing to the same bucket do not land in the same series.
	source string
}

// NewInfluxDBPrinter creates an InfluxDBPrinter pointed at the given
// InfluxDB address. The address can be given with or without the write path,
// so both "http://localhost:8086" and
// "http://localhost:8086/api/v2/write" work.
func NewInfluxDBPrinter(cfg Config) (*InfluxDBPrinter, error) {
	if cfg.InfluxDBOrg == "" {
		return nil, errors.New("InfluxDB needs an organization, give it with --influxdb-org")
	}

	if cfg.InfluxDBBucket == "" {
		return nil, errors.New("InfluxDB needs a bucket, give it with --influxdb-bucket")
	}

	if cfg.InfluxDBToken == "" {
		return nil, errors.New("InfluxDB needs an API token, give it with --influxdb-token or the INFLUXDB_TOKEN environment variable")
	}

	endpoint := cfg.InfluxDBURL

	if !strings.Contains(endpoint, "://") {
		endpoint = "http://" + endpoint
	}

	parsed, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("%q is not a valid address: %w", endpoint, err)
	}

	if parsed.Host == "" {
		return nil, fmt.Errorf("%q has no host to send the metrics to", endpoint)
	}

	if !strings.HasSuffix(endpoint, influxDBWritePath) {
		endpoint = strings.TrimSuffix(endpoint, "/") + influxDBWritePath
	}

	// The organization and the bucket are whatever the user typed, so let
	// net/url escape them instead of pasting them into the address.
	query := url.Values{}
	query.Set("org", cfg.InfluxDBOrg)
	query.Set("bucket", cfg.InfluxDBBucket)
	query.Set("precision", "ns")

	statsInterval := cfg.StatsInterval
	if statsInterval <= 0 {
		statsInterval = defaultInfluxDBStatsInterval
	}

	sendInterval := cfg.SendInterval
	if sendInterval <= 0 {
		sendInterval = defaultInfluxDBSendInterval
	}

	p := &InfluxDBPrinter{
		client:        &http.Client{Timeout: influxDBTimeout},
		endpoint:      endpoint + "?" + query.Encode(),
		token:         cfg.InfluxDBToken,
		statsInterval: statsInterval,
		source:        cfg.SourceLabel,
	}
	p.queue = newSendQueue(sendInterval, influxDBBatchSize, cfg.MaxUnsent, p.send, p.printInfluxDBError)

	return p, nil
}

// tags are put on every line, which is what makes them the columns you can
// group and filter by on the other end.
//
// The resolved IP is not one of them. Tags are what identify a series, so a
// hostname that resolves to a different address mid-run would start a new
// series and leave the old one behind. It is written as a field instead, so
// it is still on every point without splitting anything.
func (p *InfluxDBPrinter) tags(s *stats.Statistics) string {
	return fmt.Sprintf("source=%s,target=%s,port=%d,protocol=%s",
		influxDBEscaper.Replace(p.source),
		influxDBEscaper.Replace(s.Hostname),
		s.Port,
		influxDBEscaper.Replace(string(s.Protocol)),
	)
}

// line builds one line of line protocol: what was measured and on which
// target, the values themselves, and the time they were taken. An integer
// field is written with an "i" suffix and anything without one is a float,
// so a field has to keep the same form on every line or InfluxDB rejects
// the later ones.
func (p *InfluxDBPrinter) line(s *stats.Statistics, measurement, fields string) string {
	return fmt.Sprintf("%s,%s %s %d", measurement, p.tags(s), fields, time.Now().UnixNano())
}

// send POSTs one batch of lines to InfluxDB and says whether the batch is
// worth trying again. A failure does not stop the probing, but every one of
// them is printed, so an InfluxDB that stays down is never hidden.
func (p *InfluxDBPrinter) send(lines []string) (retry bool) {
	req, err := http.NewRequest(http.MethodPost, p.endpoint, strings.NewReader(strings.Join(lines, "\n")))
	if err != nil {
		p.printInfluxDBError("could not build the request: %v", err)
		return false
	}

	req.Header.Set("Authorization", "Token "+p.token)
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")
	req.Header.Set("User-Agent", version.UserAgent)

	resp, err := p.client.Do(req)
	if err != nil {
		p.printInfluxDBError("could not reach InfluxDB: %v", err)
		return true
	}
	defer resp.Body.Close()

	if resp.StatusCode/100 != 2 {
		// InfluxDB says what it did not like in the body, and that is the
		// only way to tell a wrong token from a wrong bucket.
		reason, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		p.printInfluxDBError("InfluxDB rejected the write with %s: %s", resp.Status, strings.TrimSpace(string(reason)))
	}

	// Reading the body to the end is what lets the connection be reused by
	// the next write instead of a new one being opened every time.
	_, _ = io.Copy(io.Discard, resp.Body)

	// An InfluxDB that is struggling, or asks us to slow down, may take the
	// same lines later. Anything else it rejected it would reject again.
	return resp.StatusCode/100 == 5 || resp.StatusCode == http.StatusTooManyRequests
}

// printInfluxDBError is for the errors that come from talking to InfluxDB.
// They go to the terminal rather than to InfluxDB, since an error here
// usually means InfluxDB is the thing that is not working.
func (p *InfluxDBPrinter) printInfluxDBError(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "InfluxDB Error: "+format+"\n", args...)
}

// probeMeasurement is the name a probe is written under. There is one per
// probe type, so a point carries exactly the fields of the probe that
// produced it instead of a pile of columns that are empty most of the time.
func probeMeasurement(s *stats.Statistics) string {
	switch {
	case s.IsHTTP():
		return "tcping_http"

	case s.IsUDP():
		return "tcping_udp"

	default:
		return "tcping_tcp"
	}
}

// httpFields are the extra timings an HTTP(S) probe learned. They are the
// reason to graph an HTTP target at all: a slow connect and a slow first
// byte mean different things.
func (p *InfluxDBPrinter) httpFields(s *stats.Statistics) string {
	if !s.IsHTTP() || !s.HasHTTPResponse() {
		return ""
	}

	fields := fmt.Sprintf(",status_code=%di,connect_ms=%g,ttfb_ms=%g",
		s.HTTP.StatusCode,
		msOf(s.HTTP.ConnectDuration),
		msOf(s.HTTP.TimeToFirstByte),
	)

	// Plain HTTP has no handshake and no certificate to report on.
	if s.HTTP.TLSVersion != "" {
		fields += fmt.Sprintf(",tls_handshake_ms=%g,certificate_days_remaining=%di",
			msOf(s.HTTP.TLSDuration),
			s.CertDaysRemaining(),
		)
	}

	// Only --full-page downloads the page, so there is nothing to report
	// without it.
	if s.HTTP.BodyRead {
		fields += fmt.Sprintf(",download_ms=%g,page_bytes=%di",
			msOf(s.HTTP.DownloadDuration),
			s.HTTP.BodySize,
		)
	}

	return fields
}

// udpFields are what a UDP probe learned. A reply that carried our own
// payload back is the only proof that something is really listening, and a
// refusal the only proof that nothing is, so both are worth keeping. The
// probe number goes along too, so a gap in the graph names the probe that
// was lost.
func (p *InfluxDBPrinter) udpFields(s *stats.Statistics) string {
	if !s.IsUDP() {
		return ""
	}

	return fmt.Sprintf(",probe_number=%di,reply_bytes=%di,echoed=%t,rejected=%t",
		s.UDP.ProbeNumber,
		s.UDP.ReplySize,
		s.UDP.Echoed,
		s.UDP.Rejected,
	)
}

// probeLine is what every probe writes, successful or not. The counts ride
// along with each probe so a graph can show both the last probe and how the
// run is going.
func (p *InfluxDBPrinter) probeLine(s *stats.Statistics, succeeded bool) string {
	var up int
	if succeeded {
		up = 1
	}

	// A string field has to be quoted, unlike every other field we write.
	fields := fmt.Sprintf("success=%di,successful_probes=%di,unsuccessful_probes=%di,ip=%q",
		up, s.TotalSuccessfulProbes, s.TotalUnsuccessfulProbes, s.IPStr())

	// A failed probe has no round trip time to report, but it says why. As
	// a field and not a tag, so every new reason does not start a series.
	if succeeded {
		fields += fmt.Sprintf(",rtt_ms=%g", s.LatestRTT)
	} else if s.FailureReason != "" {
		fields += fmt.Sprintf(`,reason="%s"`, influxDBStringEscaper.Replace(s.FailureReason))
	}

	fields += p.httpFields(s) + p.udpFields(s)

	return p.line(s, probeMeasurement(s), fields)
}

// endedPeriodLines report how long the target had been up, or down, when this
// probe ended it. They keep their own measurement names, which is what the
// dashboards read, and are written along with the probe that ended the period
// because that is where its length is known.
func (p *InfluxDBPrinter) endedPeriodLines(s *stats.Statistics) []string {
	var lines []string

	if s.EndedUptime != 0 {
		lines = append(lines, p.line(s, "tcping_uptime", fmt.Sprintf("seconds=%g", s.EndedUptime.Seconds())))
	}

	if s.EndedDowntime != 0 {
		lines = append(lines, p.line(s, "tcping_downtime", fmt.Sprintf("seconds=%g", s.EndedDowntime.Seconds())))
	}

	return lines
}

// statisticsLines are the summary of the run so far: the numbers you would
// otherwise only see when tcping exits. Every line of the statistics block
// the terminal prints has a field here.
//
// Times are written as milliseconds since the epoch rather than as text,
// because a string field cannot be graphed. Milliseconds rather than seconds
// because that is what Grafana's date units read, and what the rest of
// tcping's timings are already in.
func (p *InfluxDBPrinter) statisticsLines(s *stats.Statistics) []string {
	fields := fmt.Sprintf("packet_loss_percent=%g,uptime_seconds=%g,downtime_seconds=%g,outages=%di",
		s.PacketLoss(),
		s.TotalUptime.Seconds(),
		s.TotalDowntime.Seconds(),
		s.TotalOutages,
	)

	// When the run started, how long it has been going, and how much
	// trouble the hostname gave us along the way.
	fields += fmt.Sprintf(",start_time_ms=%di,run_duration_seconds=%g,hostname_resolution_retries=%di,hostname_resolution_failures=%di,hostname_changes=%di",
		s.StartTime.UnixMilli(),
		s.RuntimeSeconds(),
		s.RetriedHostnameLookups,
		s.FailedHostnameLookups,
		s.HostnameChangeCount(),
	)

	// A probe that has never happened has no timestamp, and writing a zero
	// one would put it in the year 1.
	if !s.LastSuccessfulProbe.IsZero() {
		fields += fmt.Sprintf(",last_successful_probe_ms=%di", s.LastSuccessfulProbe.UnixMilli())
	}

	if !s.LastUnsuccessfulProbe.IsZero() {
		fields += fmt.Sprintf(",last_unsuccessful_probe_ms=%di", s.LastUnsuccessfulProbe.UnixMilli())
	}

	// A streak is only known once it has ended, so a target that has not
	// changed state yet has neither of these.
	if s.LongestUptime.Duration != 0 {
		fields += fmt.Sprintf(",longest_uptime_seconds=%g,longest_uptime_start_ms=%di,longest_uptime_end_ms=%di",
			s.LongestUptime.Duration.Seconds(),
			s.LongestUptime.Start.UnixMilli(),
			s.LongestUptime.End.UnixMilli(),
		)
	}

	if s.LongestDowntime.Duration != 0 {
		fields += fmt.Sprintf(",longest_downtime_seconds=%g,longest_downtime_start_ms=%di,longest_downtime_end_ms=%di",
			s.LongestDowntime.Duration.Seconds(),
			s.LongestDowntime.Start.UnixMilli(),
			s.LongestDowntime.End.UnixMilli(),
		)
	}

	// Only the last summary of a run has an end time.
	if !s.EndTime.IsZero() {
		fields += fmt.Sprintf(",end_time_ms=%di", s.EndTime.UnixMilli())
	}

	// Without a single successful probe there is no latency to summarize,
	// and writing zeros would look like a very fast target.
	if s.TotalSuccessfulProbes > 0 {
		fields += fmt.Sprintf(",rtt_min_ms=%g,rtt_avg_ms=%g,rtt_max_ms=%g,rtt_stddev_ms=%g",
			s.RTTResults.Min,
			s.RTTResults.Average,
			s.RTTResults.Max,
			s.RTTResults.StdDev,
		)
	}

	return []string{p.line(s, "tcping_statistics", fields)}
}

// dueStatistics returns the run summary when enough time has passed since
// the last one, and nothing otherwise. Writing it along with a probe means
// no timer of its own, and it keeps the summary flowing on a run that is
// never going to be stopped by hand.
func (p *InfluxDBPrinter) dueStatistics(s *stats.Statistics) []string {
	if time.Since(p.lastStats) < p.statsInterval {
		return nil
	}

	p.lastStats = time.Now()

	// The run has not stopped, so the uptime or downtime it is in the
	// middle of is not in the totals yet. Without this the metric would sit
	// still between outages instead of climbing.
	return p.statisticsLines(s.SummaryNow())
}

// PrintStart says where the metrics are going, then leaves the terminal
// alone for the rest of the run. That is why the resolved IP goes on this
// line: no probe lines follow it, so this is the only place to see which
// address is being probed.
func (p *InfluxDBPrinter) PrintStart(s *stats.Statistics) {
	if !s.HostnameResolved() {
		fmt.Printf("Probing %s on port %d over %s%s - sending metrics to: %s\n",
			s.Hostname, s.Port, s.Protocol, viaProxy(s), p.endpoint)
		return
	}

	fmt.Printf("Probing %s (%s) on port %d over %s%s (resolved in %s ms) - sending metrics to: %s\n",
		s.Hostname, s.IPStr(), s.Port, s.Protocol, viaProxy(s), stats.FormatMs(s.NameResolutionDuration), p.endpoint)
}

// PrintNameResolutionDuration writes how long the hostname resolution took.
func (p *InfluxDBPrinter) PrintNameResolutionDuration(s *stats.Statistics) {
	p.queue.add(p.line(s, "tcping_name_resolution", fmt.Sprintf("duration_ms=%g", msOf(s.NameResolutionDuration))))
}

// PrintProbeSuccess writes the metrics of a successful probe.
func (p *InfluxDBPrinter) PrintProbeSuccess(s *stats.Statistics) {
	if s.ResolvedThisProbe {
		p.PrintNameResolutionDuration(s)
	}

	p.queue.add(p.probeLine(s, true))
	p.queue.add(p.endedPeriodLines(s)...)
	p.queue.add(p.dueStatistics(s)...)
}

// PrintProbeFailure writes the metrics of a failed probe.
func (p *InfluxDBPrinter) PrintProbeFailure(s *stats.Statistics) {
	if s.ResolvedThisProbe {
		p.PrintNameResolutionDuration(s)
	}

	p.queue.add(p.probeLine(s, false))
	p.queue.add(p.endedPeriodLines(s)...)
	p.queue.add(p.dueStatistics(s)...)
}

// PrintStatistics writes the summary of the run so far.
func (p *InfluxDBPrinter) PrintStatistics(s *stats.Statistics) {
	p.lastStats = time.Now()
	p.queue.add(p.statisticsLines(s)...)
}

// PrintRetryingToResolve has no number behind it, so it goes to the terminal.
func (p *InfluxDBPrinter) PrintRetryingToResolve(hostname string) {
	fmt.Fprintf(os.Stderr, "retrying to resolve %s\n", hostname)
}

// PrintError goes to the terminal without the InfluxDB Error prefix, since
// the errors given to it, such as a failed name lookup, are not InfluxDB's.
func (p *InfluxDBPrinter) PrintError(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// Shutdown writes the final statistics, along with every line still waiting
// to be written, and closes the connection to InfluxDB.
func (p *InfluxDBPrinter) Shutdown(s *stats.Statistics) {
	p.PrintStatistics(s)
	p.queue.close()
	p.client.CloseIdleConnections()
}
