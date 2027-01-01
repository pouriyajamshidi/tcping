package printers

import "time"

// Config holds all configuration options for Printer creation
type Config struct {
	OutputJSON        bool
	PrettyJSON        bool
	JSONURL           string // Address of an HTTP server to POST the JSON events to. Empty unless --json-url was given.
	NoColor           bool
	WithTimestamp     bool
	WithSourceAddress bool
	OmitStatistics    bool // Do not show the statistics. Only available for terminal printers
	Verbose           bool // Show everything an HTTP(S) probe learned, not just the status.
	OutputSQLitePath  string
	OutputCSVPath     string
	CSVNoTimestamp    bool // Omit the date/time suffix from CSV filenames, using OutputCSVPath as-is.
	ResolveEveryProbe bool // The hostname is looked up before every probe, so the CSV gets a column for how long that took.

	Target string
	Port   uint16

	OTLPURL    string // Address of an OTLP HTTP endpoint, such as Grafana Alloy. Empty unless --otlp was given.
	OTLPHeader string // Extra header sent to the OTLP endpoint as "Name: value", from the --otlp-header flag or the OTLP_HEADER environment variable.

	InfluxDBURL    string // Address of an InfluxDB server. Empty unless --influxdb was given.
	InfluxDBOrg    string // InfluxDB organization to write to.
	InfluxDBBucket string // InfluxDB bucket to write to.
	InfluxDBToken  string // InfluxDB API token, from the --influxdb-token flag or the INFLUXDB_TOKEN environment variable.

	StatsInterval time.Duration // How often the run summary is sent to the OTLP endpoint or InfluxDB. Defaults to 10 seconds.
	SendInterval  time.Duration // The longest results wait before they are sent to the OTLP endpoint or InfluxDB. A full batch is sent sooner. Defaults to 5 seconds.
	MaxUnsent     int           // The most results kept while the JSON server, OTLP endpoint or InfluxDB cannot be reached. Defaults to 10,000.
	SourceLabel   string        // Names the machine tcping runs on in the metrics sent to the OTLP endpoint and InfluxDB. Defaults to the hostname.
}
