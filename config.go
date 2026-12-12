package monitorio

import (
	"io"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

// Package-level settings. Each is initialised from the matching environment
// variable when the package is loaded and can be overridden in code.
var (
	// APIKey authenticates pings and requests to the REST API
	// (MONITORIO_API_KEY, falling back to CRONITOR_API_KEY).
	APIKey string
	// APIVersion pins the Monitor API version, sent as the Monitorio-Version
	// and Cronitor-Version headers when set
	// (MONITORIO_API_VERSION, falling back to CRONITOR_API_VERSION).
	APIVersion string
	// Environment is sent as the `env` ping parameter when set
	// (MONITORIO_ENVIRONMENT, falling back to CRONITOR_ENVIRONMENT).
	Environment string
	// Timeout applies to Monitor API calls (MONITORIO_TIMEOUT, falling back to
	// CRONITOR_TIMEOUT, in seconds). Defaults to 10 seconds.
	Timeout = DefaultTimeout
	// ConfigPath is the path to a monitorio.yaml file
	// (MONITORIO_CONFIG, falling back to CRONITOR_CONFIG).
	ConfigPath string

	// IngestKey is the ingest key of an Error App
	// (MONITORIO_INGEST_KEY, falling back to CRONITOR_INGEST_KEY).
	// CaptureException and CaptureMessage send nothing until it is set. It is
	// a bare key: a URL or DSN is not accepted. Pings are sent with it when
	// no API key is set, so an ingest key alone sends error events and job
	// pings. Monitor sync and the REST API need APIKey.
	IngestKey string
	// IngestURL is the host that telemetry pings and error events are sent
	// to (MONITORIO_INGEST_URL, falling back to CRONITOR_INGEST_URL). Pings go
	// to {IngestURL}/p/{key}/{monitor_key} and error events to {IngestURL}/e.
	// A value without a scheme gets https:// and a path prefix is kept. EU
	// accounts set it to https://eu.ingest.monitor.io; https://eu.cronitor.link
	// still works and is treated the same.
	//
	// A request that gets no HTTP response from the first host is sent to
	// the next: https://ingest.monitor.io, https://cronitor.link, then
	// https://monitor.io; for EU accounts https://eu.ingest.monitor.io,
	// then https://eu.cronitor.link. Each host gets the request once, so it
	// fails after at most IngestTimeout for each. When a later host answers,
	// requests go to it first for 5 minutes, and to the others when it does
	// not answer. Any other IngestURL, such as a proxy, is the only host a
	// request is sent to, and a connection error is retried on it.
	IngestURL = DefaultIngestURL
	// IngestTimeout applies to every telemetry ping and every error event
	// (MONITORIO_INGEST_TIMEOUT, falling back to CRONITOR_INGEST_TIMEOUT, in
	// seconds). Defaults to 5 seconds; a value that is not positive gives the
	// default.
	IngestTimeout = DefaultIngestTimeout
	// Release is sent as the release of captured events
	// (MONITORIO_RELEASE, falling back to CRONITOR_RELEASE).
	Release string
	// CaptureExceptions controls whether Job, NewJob and RunJob send an error
	// event when the job fails. WithCaptureExceptions overrides it per job.
	CaptureExceptions = true
	// PanicFlushTimeout is how long a panic that is raised again waits for
	// its event to be sent: in RecoverAndRepanic, Go, Middleware and the
	// framework integrations. The wait keeps the event of a panic that ends
	// the process. A web server survives the panic of a request and can set
	// it to 0, which turns the wait off: the event is then sent in the
	// background like any other. Defaults to 2 seconds.
	PanicFlushTimeout = DefaultPanicFlushTimeout

	// MonitorAPIURL is the base URL of the Monitor API. Override it to point
	// at a test server. Error App and Error Group calls use the same URL
	// without its last path segment.
	MonitorAPIURL = DefaultMonitorAPIURL

	// Logger receives diagnostic messages. Set it to log.New(io.Discard, "", 0)
	// or nil to silence the package.
	Logger = log.New(os.Stderr, "monitorio: ", log.LstdFlags)
)

// Defaults for the package-level settings.
const (
	DefaultTimeout           = 10 * time.Second
	DefaultIngestTimeout     = 5 * time.Second
	DefaultPanicFlushTimeout = 2 * time.Second
	DefaultIngestURL         = "https://ingest.monitor.io"
	DefaultMonitorAPIURL     = "https://monitor.io/api/monitors"
)

func init() {
	LoadEnv()
}

// LoadEnv (re)reads the package settings from the MONITORIO_* environment
// variables, falling back to CRONITOR_* when the MONITORIO_* variable is unset.
// It is called automatically when the package is initialised.
func LoadEnv() {
	APIKey = envString("MONITORIO_API_KEY", "CRONITOR_API_KEY")
	APIVersion = envString("MONITORIO_API_VERSION", "CRONITOR_API_VERSION")
	Environment = envString("MONITORIO_ENVIRONMENT", "CRONITOR_ENVIRONMENT")
	ConfigPath = envString("MONITORIO_CONFIG", "CRONITOR_CONFIG")
	Timeout = envSeconds("MONITORIO_TIMEOUT", "CRONITOR_TIMEOUT", DefaultTimeout)
	IngestKey = envString("MONITORIO_INGEST_KEY", "CRONITOR_INGEST_KEY")
	IngestURL = envString("MONITORIO_INGEST_URL", "CRONITOR_INGEST_URL")
	if IngestURL == "" {
		IngestURL = DefaultIngestURL
	}
	IngestTimeout = envSeconds("MONITORIO_INGEST_TIMEOUT", "CRONITOR_INGEST_TIMEOUT", DefaultIngestTimeout)
	Release = envString("MONITORIO_RELEASE", "CRONITOR_RELEASE")
}

// envString returns the value of primary when non-empty, otherwise fallback.
func envString(primary, fallback string) string {
	if v := os.Getenv(primary); v != "" {
		return v
	}
	return os.Getenv(fallback)
}

// envSeconds reads a duration in seconds from primary, falling back to legacy.
// A value that is not a positive, finite number is logged and gives fallback.
func envSeconds(primary, legacy string, fallback time.Duration) time.Duration {
	name, raw := primary, os.Getenv(primary)
	if raw == "" {
		name, raw = legacy, os.Getenv(legacy)
	}
	if raw == "" {
		return fallback
	}
	secs, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || !(secs > 0) || secs > math.MaxInt64/float64(time.Second) {
		logger().Printf("ignoring invalid %s %q", name, raw)
		return fallback
	}
	return time.Duration(secs * float64(time.Second))
}

var discardLogger = log.New(io.Discard, "", 0)

// sdkLogger writes this SDK's own log lines. An event captured while one is
// written, by a logging integration that Logger writes to, is dropped.
type sdkLogger struct{ l *log.Logger }

func (s sdkLogger) Print(v ...any) {
	defer markSDKLog()()
	s.l.Print(v...)
}

func (s sdkLogger) Printf(format string, v ...any) {
	defer markSDKLog()()
	s.l.Printf(format, v...)
}

// logger writes to Logger, or discards everything when Logger is nil.
func logger() sdkLogger {
	if l := Logger; l != nil {
		return sdkLogger{l}
	}
	return sdkLogger{discardLogger}
}

// ingestTimeout is the time allowed for one ping or one error event.
func ingestTimeout() time.Duration {
	if IngestTimeout <= 0 {
		return DefaultIngestTimeout
	}
	return IngestTimeout
}

// ingestBaseURL is an IngestURL with a scheme and without a trailing slash,
// or DefaultIngestURL for an empty one. Its result decides the hosts of
// pings and of error events; see hostsFor.
func ingestBaseURL(ingestURL string) string {
	raw := strings.TrimSpace(ingestURL)
	if raw == "" {
		raw = DefaultIngestURL
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	return strings.TrimRight(raw, "/")
}
