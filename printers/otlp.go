package printers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/internal/version"

	"github.com/pouriyajamshidi/tcping/v3/stats"
)

// The OTLP JSON payload we POST to the endpoint. It is the same envelope every
// time: one resource that says who we are, one scope, and the metrics we
// filled in for this event. Hand-written because OTLP over HTTP accepts
// plain JSON, so there is no need for protobuf or an SDK.
type otlpPayload struct {
	ResourceMetrics []otlpResourceMetrics `json:"resourceMetrics"`
}

type otlpResourceMetrics struct {
	Resource     otlpResource       `json:"resource"`
	ScopeMetrics []otlpScopeMetrics `json:"scopeMetrics"`
}

type otlpResource struct {
	Attributes []otlpAttr `json:"attributes"`
}

type otlpScopeMetrics struct {
	Metrics []otlpMetric `json:"metrics"`
}

// otlpMetric carries either a gauge or a sum, never both. A gauge is a value
// that goes up and down (a latency), a sum is a running total that only goes
// up (the probe count).
type otlpMetric struct {
	Name  string      `json:"name"`
	Unit  string      `json:"unit,omitempty"`
	Gauge *otlpPoints `json:"gauge,omitempty"`
	Sum   *otlpSum    `json:"sum,omitempty"`
}

type otlpPoints struct {
	DataPoints []otlpPoint `json:"dataPoints"`
}

type otlpSum struct {
	DataPoints             []otlpPoint `json:"dataPoints"`
	AggregationTemporality int         `json:"aggregationTemporality"`
	IsMonotonic            bool        `json:"isMonotonic"`
}

type otlpPoint struct {
	Value      float64    `json:"asDouble"`
	StartTime  string     `json:"startTimeUnixNano,omitempty"`
	Time       string     `json:"timeUnixNano"`
	Attributes []otlpAttr `json:"attributes,omitempty"`
}

type otlpAttr struct {
	Key   string        `json:"key"`
	Value otlpAttrValue `json:"value"`
}

type otlpAttrValue struct {
	String string `json:"stringValue"`
}

const (
	// OTLP's word for "this point carries the running total since
	// StartTime", which is exactly what our counters already hold.
	otlpCumulative = 2

	// Sends go out in the background, so a slow one does not hold up the
	// probing, and an endpoint that takes its time can be given it.
	otlpTimeout = 15 * time.Second

	// One send every few seconds instead of one per probe is far less work
	// for the endpoint.
	otlpSendInterval = 5 * time.Second

	// The most metrics a single send carries, so metrics that piled up while
	// the endpoint was down go out in sends of a sane size once it is back.
	otlpBatchSize = 1000

	otlpMetricsPath = "/v1/metrics"

	// Used when the caller did not ask for an interval, so a zero value
	// does not end up meaning "send the summary with every probe".
	defaultOTLPStatsInterval = 10 * time.Second
)

func attr(key, value string) otlpAttr {
	return otlpAttr{Key: key, Value: otlpAttrValue{String: value}}
}

// unixNano is how OTLP JSON wants a timestamp: nanoseconds since the epoch,
// as a string, because the number does not survive a JSON float.
func unixNano(t time.Time) string {
	return strconv.FormatInt(t.UnixNano(), 10)
}

// OTLPPrinter sends probe results as OTLP metrics instead of printing them,
// to anything that speaks OTLP over HTTP, such as Grafana Alloy or the
// OpenTelemetry Collector. Those forward them to a store like Prometheus, so
// a run shows up as a graph rather than as lines of text.
//
// The metrics are not sent as each probe ends. They wait in a sendQueue,
// which sends them in batches every few seconds from a goroutine of its own.
type OTLPPrinter struct {
	client    *http.Client
	endpoint  string
	queue     *sendQueue[otlpMetric]
	startTime time.Time // Beginning of the run, which every counter is measured from.
	lastStats time.Time // When the run summary was last sent. Zero, so the first probe carries one.
	// How often the run summary rides along with a probe. Without it the
	// summary would only be sent when you press Enter or when tcping exits,
	// which never happens on a long run that no one is watching.
	statsInterval time.Duration
	headerName    string
	headerValue   string
	cfg           Config
}

// NewOTLPPrinter creates an OTLPPrinter pointed at the given address.
// The address can be given with or without the OTLP path, so both
// "http://localhost:4318" and "http://localhost:4318/v1/metrics" work.
func NewOTLPPrinter(cfg Config) (*OTLPPrinter, error) {
	endpoint := cfg.OTLPURL

	if !strings.Contains(endpoint, "://") {
		endpoint = "http://" + endpoint
	}

	if !strings.HasSuffix(endpoint, otlpMetricsPath) {
		endpoint = strings.TrimSuffix(endpoint, "/") + otlpMetricsPath
	}

	statsInterval := cfg.StatsInterval
	if statsInterval <= 0 {
		statsInterval = defaultOTLPStatsInterval
	}

	// Hosted backends want a token, and each one wants it in a different
	// header, so we take the whole header rather than just the token.
	var headerName, headerValue string
	if cfg.OTLPHeader != "" {
		name, value, ok := strings.Cut(cfg.OTLPHeader, ":")
		if !ok || strings.TrimSpace(name) == "" {
			return nil, errors.New(`the OTLP header must look like "Name: value", for example "Authorization: Bearer <token>"`)
		}
		headerName = strings.TrimSpace(name)
		headerValue = strings.TrimSpace(value)
	}

	p := &OTLPPrinter{
		client:        &http.Client{Timeout: otlpTimeout},
		endpoint:      endpoint,
		startTime:     time.Now(),
		statsInterval: statsInterval,
		headerName:    headerName,
		headerValue:   headerValue,
		cfg:           cfg,
	}
	p.queue = newSendQueue(otlpSendInterval, otlpBatchSize, p.send, p.printOTLPError)

	return p, nil
}

// labels are the attributes put on every data point, which is what makes
// them Prometheus labels on the other end. Anything extra for a single
// metric is passed in, and each call builds its own slice so two callers
// can never scribble over each other's labels.
//
// The source label says which machine the probe was sent from. It has to be
// a data point attribute rather than a resource attribute, because Alloy's
// Prometheus exporter puts resource attributes on a separate target_info
// metric instead of on the series itself.
//
// The resolved IP is deliberately not here. It is part of what identifies a
// series, so a hostname that resolves to a different address mid-run would
// start a new series and leave the old one behind. It is sent on its own as
// tcping_target_address instead.
func (p *OTLPPrinter) labels(s *stats.Statistics, extra ...otlpAttr) []otlpAttr {
	labels := []otlpAttr{
		attr("source", p.cfg.SourceLabel),
		attr("target", s.Hostname),
		attr("port", s.PortStr()),
		attr("protocol", s.ProtocolStr()),
	}

	return append(labels, extra...)
}

// gauge is a single measurement taken right now.
func (p *OTLPPrinter) gauge(name, unit string, value float64, labels []otlpAttr) otlpMetric {
	return otlpMetric{
		Name: name,
		Unit: unit,
		Gauge: &otlpPoints{
			DataPoints: []otlpPoint{{
				Value:      value,
				Time:       unixNano(time.Now()),
				Attributes: labels,
			}},
		},
	}
}

// counter is a running total for the whole run. Prometheus works out the
// rate itself, so we always send the total rather than what changed.
func (p *OTLPPrinter) counter(name, unit string, points ...otlpPoint) otlpMetric {
	now := unixNano(time.Now())
	start := unixNano(p.startTime)

	for i := range points {
		points[i].Time = now
		points[i].StartTime = start
	}

	return otlpMetric{
		Name: name,
		Unit: unit,
		Sum: &otlpSum{
			DataPoints:             points,
			AggregationTemporality: otlpCumulative,
			IsMonotonic:            true,
		},
	}
}

// send POSTs one batch of metrics to the endpoint and says whether the
// batch is worth trying again. A failure does not stop the probing, but
// every one of them is printed, so an endpoint that stays down is never
// hidden.
func (p *OTLPPrinter) send(metrics []otlpMetric) (retry bool) {
	payload := otlpPayload{
		ResourceMetrics: []otlpResourceMetrics{{
			Resource: otlpResource{
				Attributes: []otlpAttr{attr("service.name", "tcping")},
			},
			ScopeMetrics: []otlpScopeMetrics{{Metrics: metrics}},
		}},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		p.printOTLPError("could not encode metrics: %v", err)
		return false
	}

	req, err := http.NewRequest(http.MethodPost, p.endpoint, bytes.NewReader(body))
	if err != nil {
		p.printOTLPError("could not build the request: %v", err)
		return false
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", version.UserAgent)
	if p.headerName != "" {
		req.Header.Set(p.headerName, p.headerValue)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		p.printOTLPError("could not reach the endpoint: %v", err)
		return true
	}
	defer resp.Body.Close()

	// Reading the body to the end is what lets the connection be reused by
	// the next send instead of a new one being opened every time.
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode/100 != 2 {
		p.printOTLPError("the OTLP endpoint rejected the metrics with %s", resp.Status)
	}

	// An endpoint that is struggling, or asks us to slow down, may take the
	// same metrics later. Anything else it rejected it would reject again.
	return resp.StatusCode/100 == 5 || resp.StatusCode == http.StatusTooManyRequests
}

// printOTLPError is for the errors that come from talking to the endpoint.
// They go to the terminal rather than to the endpoint, since an error here
// usually means the endpoint is the thing that is not working.
func (p *OTLPPrinter) printOTLPError(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "OTLP Error: "+format+"\n", args...)
}

// msOf turns a duration into milliseconds, the unit the rest of tcping
// reports latencies in.
func msOf(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}

// httpMetrics are the extra timings an HTTP(S) probe learned. They are the
// reason to graph an HTTP target at all: a slow connect and a slow first
// byte mean different things.
func (p *OTLPPrinter) httpMetrics(s *stats.Statistics) []otlpMetric {
	if !s.IsHTTP() || !s.HasHTTPResponse() {
		return nil
	}

	labels := p.labels(s)

	metrics := []otlpMetric{
		p.gauge("tcping_http_status_code", "", float64(s.HTTP.StatusCode), labels),
		p.gauge("tcping_http_connect_milliseconds", "ms", msOf(s.HTTP.ConnectDuration), labels),
		p.gauge("tcping_http_time_to_first_byte_milliseconds", "ms", msOf(s.HTTP.TimeToFirstByte), labels),
	}

	// Only --full-page downloads the page, so there is nothing to report
	// without it.
	if s.HTTP.BodyRead {
		metrics = append(metrics,
			p.gauge("tcping_http_download_milliseconds", "ms", msOf(s.HTTP.DownloadDuration), labels),
			p.gauge("tcping_http_page_bytes", "By", float64(s.HTTP.BodySize), labels),
		)
	}

	if s.HTTP.TLSVersion == "" {
		return metrics
	}

	return append(metrics,
		p.gauge("tcping_http_tls_handshake_milliseconds", "ms", msOf(s.HTTP.TLSDuration), labels),
		p.gauge("tcping_certificate_days_remaining", "d", float64(s.CertDaysRemaining()), labels),
	)
}

// oneIf is how a yes or no is sent, since a metric can only carry a number.
func oneIf(b bool) float64 {
	if b {
		return 1
	}

	return 0
}

// udpMetrics are what a UDP probe learned. A reply that carried our own
// payload back is the only proof that something is really listening, and an
// ICMP refusal the only proof that nothing is, so both are worth a graph.
func (p *OTLPPrinter) udpMetrics(s *stats.Statistics) []otlpMetric {
	if !s.IsUDP() {
		return nil
	}

	labels := p.labels(s)

	return []otlpMetric{
		p.gauge("tcping_udp_reply_echoed", "", oneIf(s.UDP.Echoed), labels),
		p.gauge("tcping_udp_port_unreachable", "", oneIf(s.UDP.Rejected), labels),
		p.gauge("tcping_udp_reply_bytes", "By", float64(s.UDP.ReplySize), labels),
	}
}

// rttOf widens an RTT for a data point, which can only carry a float64.
// Rounding to three decimals, the precision the console printers use, keeps
// the widening from turning 2.1 into 2.0999999046325684.
func rttOf(rtt float32) float64 {
	return math.Round(float64(rtt)*1000) / 1000
}

// probeMetrics is what every probe sends, successful or not. The gauge says
// what just happened and the counter says how the run is going, so a graph
// can show both the last probe and the trend.
func (p *OTLPPrinter) probeMetrics(s *stats.Statistics, succeeded bool) []otlpMetric {
	metrics := []otlpMetric{
		p.gauge("tcping_probe_success", "", oneIf(succeeded), p.labels(s)),
		// Always 1. The value means nothing, the labels are the point: this
		// is where you look up which address the target resolved to.
		p.gauge("tcping_target_address", "", 1, p.labels(s, attr("ip", s.IPStr()))),
		p.counter("tcping_probes_total", "",
			otlpPoint{
				Value:      float64(s.TotalSuccessfulProbes),
				Attributes: p.labels(s, attr("result", "success")),
			},
			otlpPoint{
				Value:      float64(s.TotalUnsuccessfulProbes),
				Attributes: p.labels(s, attr("result", "failure")),
			},
		),
	}

	// A failed probe has no round trip time to report.
	if succeeded {
		metrics = append(metrics, p.gauge("tcping_probe_rtt_milliseconds", "ms", rttOf(s.LatestRTT), p.labels(s)))
	}

	// The probe that ends an uptime or a downtime is where its length is
	// known, so that is where it is sent.
	if s.EndedUptime != 0 {
		metrics = append(metrics, p.gauge("tcping_last_uptime_seconds", "s", s.EndedUptime.Seconds(), p.labels(s)))
	}

	if s.EndedDowntime != 0 {
		metrics = append(metrics, p.gauge("tcping_last_downtime_seconds", "s", s.EndedDowntime.Seconds(), p.labels(s)))
	}

	metrics = append(metrics, p.httpMetrics(s)...)

	return append(metrics, p.udpMetrics(s)...)
}

// statisticsMetrics is the summary of the run so far: the numbers you would
// otherwise only see when tcping exits. Every line of the statistics block
// the terminal prints has a metric here.
//
// Times are sent as milliseconds since the epoch rather than as text,
// because a metric can only carry a number. Milliseconds rather than seconds
// because that is what Grafana's date units read, and what the rest of
// tcping's timings are already in.
func (p *OTLPPrinter) statisticsMetrics(s *stats.Statistics) []otlpMetric {
	labels := p.labels(s)

	metrics := []otlpMetric{
		p.gauge("tcping_packet_loss_percent", "%", float64(s.PacketLoss()), labels),
		p.gauge("tcping_start_time_milliseconds", "ms", float64(s.StartTime.UnixMilli()), labels),
		p.gauge("tcping_run_duration_seconds", "s", s.RuntimeSeconds(), labels),
		p.counter("tcping_uptime_seconds_total", "s",
			otlpPoint{Value: s.TotalUptime.Seconds(), Attributes: p.labels(s)},
		),
		p.counter("tcping_downtime_seconds_total", "s",
			otlpPoint{Value: s.TotalDowntime.Seconds(), Attributes: p.labels(s)},
		),
		p.counter("tcping_outages_total", "",
			otlpPoint{Value: float64(s.TotalOutages), Attributes: p.labels(s)},
		),
		p.counter("tcping_hostname_resolution_retries_total", "",
			otlpPoint{Value: float64(s.RetriedHostnameLookups), Attributes: p.labels(s)},
		),
		p.counter("tcping_hostname_resolution_failures_total", "",
			otlpPoint{Value: float64(s.FailedHostnameLookups), Attributes: p.labels(s)},
		),
		p.counter("tcping_hostname_changes_total", "",
			otlpPoint{Value: float64(s.HostnameChangeCount()), Attributes: p.labels(s)},
		),
	}

	// A probe that has never happened has no timestamp, and sending a zero
	// one would put it in the year 1.
	if !s.LastSuccessfulProbe.IsZero() {
		metrics = append(metrics,
			p.gauge("tcping_last_successful_probe_milliseconds", "ms", float64(s.LastSuccessfulProbe.UnixMilli()), labels),
		)
	}

	if !s.LastUnsuccessfulProbe.IsZero() {
		metrics = append(metrics,
			p.gauge("tcping_last_unsuccessful_probe_milliseconds", "ms", float64(s.LastUnsuccessfulProbe.UnixMilli()), labels),
		)
	}

	// A streak is only known once it has ended, so a target that has not
	// changed state yet has neither of these.
	if s.LongestUptime.Duration != 0 {
		metrics = append(metrics,
			p.gauge("tcping_longest_uptime_seconds", "s", s.LongestUptime.Duration.Seconds(), labels),
			p.gauge("tcping_longest_uptime_start_milliseconds", "ms", float64(s.LongestUptime.Start.UnixMilli()), labels),
			p.gauge("tcping_longest_uptime_end_milliseconds", "ms", float64(s.LongestUptime.End.UnixMilli()), labels),
		)
	}

	if s.LongestDowntime.Duration != 0 {
		metrics = append(metrics,
			p.gauge("tcping_longest_downtime_seconds", "s", s.LongestDowntime.Duration.Seconds(), labels),
			p.gauge("tcping_longest_downtime_start_milliseconds", "ms", float64(s.LongestDowntime.Start.UnixMilli()), labels),
			p.gauge("tcping_longest_downtime_end_milliseconds", "ms", float64(s.LongestDowntime.End.UnixMilli()), labels),
		)
	}

	// Only the last summary of a run has an end time.
	if !s.EndTime.IsZero() {
		metrics = append(metrics,
			p.gauge("tcping_end_time_milliseconds", "ms", float64(s.EndTime.UnixMilli()), labels),
		)
	}

	// Without a single successful probe there is no latency to summarize,
	// and sending zeros would look like a very fast target.
	if s.TotalSuccessfulProbes > 0 {
		metrics = append(metrics,
			p.gauge("tcping_rtt_milliseconds", "ms", rttOf(s.RTTResults.Min), p.labels(s, attr("stat", "min"))),
			p.gauge("tcping_rtt_milliseconds", "ms", rttOf(s.RTTResults.Average), p.labels(s, attr("stat", "avg"))),
			p.gauge("tcping_rtt_milliseconds", "ms", rttOf(s.RTTResults.Max), p.labels(s, attr("stat", "max"))),
			p.gauge("tcping_rtt_milliseconds", "ms", rttOf(s.RTTResults.StdDev), p.labels(s, attr("stat", "stddev"))),
		)
	}

	return metrics
}

// dueStatistics returns the run summary when enough time has passed since
// the last one, and nothing otherwise. Sending it along with a probe means
// no timer of its own, and it keeps the summary flowing on a run that is
// never going to be stopped by hand.
func (p *OTLPPrinter) dueStatistics(s *stats.Statistics) []otlpMetric {
	if time.Since(p.lastStats) < p.statsInterval {
		return nil
	}

	p.lastStats = time.Now()

	// The run has not stopped, so the uptime or downtime it is in the
	// middle of is not in the totals yet. Without this the metric would sit
	// still between outages instead of climbing.
	return p.statisticsMetrics(s.SummaryNow())
}

// PrintStart says where the metrics are going, then leaves the terminal
// alone for the rest of the run.
func (p *OTLPPrinter) PrintStart(s *stats.Statistics) {
	if !s.HostnameResolved() {
		fmt.Printf("Probing %s on port %d over %s%s - sending metrics to: %s\n",
			s.Hostname, s.Port, s.ProtocolStr(), viaProxy(s), p.endpoint)
		return
	}

	fmt.Printf("Probing %s (%s) on port %d over %s%s (resolved in %s ms) - sending metrics to: %s\n",
		s.Hostname, s.IPStr(), s.Port, s.ProtocolStr(), viaProxy(s), s.NameResolutionDurationStr(), p.endpoint)
}

// PrintNameResolutionDuration sends how long the hostname resolution took.
func (p *OTLPPrinter) PrintNameResolutionDuration(s *stats.Statistics) {
	p.queue.add(p.gauge("tcping_name_resolution_milliseconds", "ms", msOf(s.NameResolutionDuration), p.labels(s)))
}

// PrintProbeSuccess sends the metrics of a successful probe.
func (p *OTLPPrinter) PrintProbeSuccess(s *stats.Statistics) {
	if s.ResolvedThisProbe {
		p.PrintNameResolutionDuration(s)
	}

	p.queue.add(p.probeMetrics(s, true)...)
	p.queue.add(p.dueStatistics(s)...)
}

// PrintProbeFailure sends the metrics of a failed probe.
func (p *OTLPPrinter) PrintProbeFailure(s *stats.Statistics) {
	if s.ResolvedThisProbe {
		p.PrintNameResolutionDuration(s)
	}

	p.queue.add(p.probeMetrics(s, false)...)
	p.queue.add(p.dueStatistics(s)...)
}

// PrintStatistics sends the summary of the run so far.
func (p *OTLPPrinter) PrintStatistics(s *stats.Statistics) {
	p.lastStats = time.Now()
	p.queue.add(p.statisticsMetrics(s)...)
}

// PrintRetryingToResolve has no number behind it, so it goes to the terminal.
func (p *OTLPPrinter) PrintRetryingToResolve(hostname string) {
	fmt.Fprintf(os.Stderr, "retrying to resolve %s\n", hostname)
}

// PrintError goes to the terminal without the OTLP Error prefix, since the
// errors given to it, such as a failed name lookup, are not the endpoint's.
func (p *OTLPPrinter) PrintError(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// Shutdown sends the final statistics, along with every metric still
// waiting to be sent, and closes the connection to the endpoint. Statistics
// are already finalized by finalizeStatistics by the time this runs. It does
// not exit the program - that decision belongs to the caller, not the
// printer.
func (p *OTLPPrinter) Shutdown(s *stats.Statistics) {
	p.PrintStatistics(s)
	p.queue.close()
	p.client.CloseIdleConnections()
}
