package monitorio

import (
	"testing"
	"time"
)

func clearAllEnvVars(t *testing.T) {
	t.Helper()
	for _, prefix := range []string{"MONITORIO_", "CRONITOR_"} {
		for _, suffix := range []string{
			"API_KEY", "API_VERSION", "ENVIRONMENT", "TIMEOUT", "CONFIG",
			"INGEST_KEY", "INGEST_URL", "INGEST_TIMEOUT", "RELEASE",
		} {
			t.Setenv(prefix+suffix, "")
		}
	}
}

func TestLoadEnvDefaults(t *testing.T) {
	clearAllEnvVars(t)
	LoadEnv()
	if APIKey != "" || APIVersion != "" || Environment != "" || ConfigPath != "" {
		t.Fatalf("expected empty settings, got %q %q %q %q", APIKey, APIVersion, Environment, ConfigPath)
	}
	if Timeout != 10*time.Second {
		t.Fatalf("default timeout should be 10s, got %v", Timeout)
	}
}

func TestLoadEnvReadsMonitorioVariables(t *testing.T) {
	clearAllEnvVars(t)
	t.Setenv("MONITORIO_API_KEY", "env-key")
	t.Setenv("MONITORIO_API_VERSION", "2025-11-28")
	t.Setenv("MONITORIO_ENVIRONMENT", "staging")
	t.Setenv("MONITORIO_TIMEOUT", "30")
	t.Setenv("MONITORIO_CONFIG", "./testdata/monitorio.yaml")
	t.Setenv("MONITORIO_INGEST_KEY", "0123456789abcdef0123456789abcdef")
	t.Setenv("MONITORIO_INGEST_URL", "https://eu.ingest.monitor.io")
	t.Setenv("MONITORIO_INGEST_TIMEOUT", "2.5")
	t.Setenv("MONITORIO_RELEASE", "2.4.1")
	LoadEnv()
	t.Cleanup(func() { resetSettings() })

	if APIKey != "env-key" || APIVersion != "2025-11-28" || Environment != "staging" {
		t.Fatalf("settings not loaded from MONITORIO_* env: %q %q %q", APIKey, APIVersion, Environment)
	}
	if Timeout != 30*time.Second {
		t.Fatalf("timeout should be 30s, got %v", Timeout)
	}
	if ConfigPath != "./testdata/monitorio.yaml" {
		t.Fatalf("config path not loaded: %q", ConfigPath)
	}
	if IngestKey != "0123456789abcdef0123456789abcdef" || IngestURL != "https://eu.ingest.monitor.io" || Release != "2.4.1" {
		t.Fatalf("ingest settings not loaded from MONITORIO_* env: %q %q %q", IngestKey, IngestURL, Release)
	}
	if IngestTimeout != 2500*time.Millisecond {
		t.Fatalf("ingest timeout should be 2.5s, got %v", IngestTimeout)
	}
}

func TestLoadEnvFallsBackToCronitorVariables(t *testing.T) {
	clearAllEnvVars(t)
	t.Setenv("CRONITOR_API_KEY", "legacy-key")
	t.Setenv("CRONITOR_API_VERSION", "2020-10-01")
	t.Setenv("CRONITOR_ENVIRONMENT", "legacy-staging")
	t.Setenv("CRONITOR_TIMEOUT", "25")
	t.Setenv("CRONITOR_CONFIG", "./testdata/monitorio.yaml")
	t.Setenv("CRONITOR_INGEST_KEY", "abcdef0123456789abcdef0123456789")
	t.Setenv("CRONITOR_INGEST_URL", "https://eu.cronitor.link")
	t.Setenv("CRONITOR_INGEST_TIMEOUT", "3.5")
	t.Setenv("CRONITOR_RELEASE", "1.9.0")
	LoadEnv()
	t.Cleanup(func() { resetSettings() })

	if APIKey != "legacy-key" || APIVersion != "2020-10-01" || Environment != "legacy-staging" {
		t.Fatalf("settings did not fall back to CRONITOR_* env: %q %q %q", APIKey, APIVersion, Environment)
	}
	if Timeout != 25*time.Second {
		t.Fatalf("timeout should be 25s, got %v", Timeout)
	}
	if ConfigPath != "./testdata/monitorio.yaml" {
		t.Fatalf("config path did not fall back: %q", ConfigPath)
	}
	if IngestKey != "abcdef0123456789abcdef0123456789" || IngestURL != "https://eu.cronitor.link" || Release != "1.9.0" {
		t.Fatalf("ingest settings did not fall back to CRONITOR_* env: %q %q %q", IngestKey, IngestURL, Release)
	}
	if IngestTimeout != 3500*time.Millisecond {
		t.Fatalf("ingest timeout should be 3.5s, got %v", IngestTimeout)
	}
}

func TestLoadEnvMonitorioWinsOverCronitor(t *testing.T) {
	clearAllEnvVars(t)
	t.Setenv("CRONITOR_API_KEY", "legacy-key")
	t.Setenv("MONITORIO_API_KEY", "new-key")
	t.Setenv("CRONITOR_API_VERSION", "2020-10-01")
	t.Setenv("MONITORIO_API_VERSION", "2025-11-28")
	t.Setenv("CRONITOR_ENVIRONMENT", "legacy-env")
	t.Setenv("MONITORIO_ENVIRONMENT", "new-env")
	t.Setenv("CRONITOR_TIMEOUT", "30")
	t.Setenv("MONITORIO_TIMEOUT", "15")
	t.Setenv("CRONITOR_CONFIG", "./cronitor.yaml")
	t.Setenv("MONITORIO_CONFIG", "./monitorio.yaml")
	t.Setenv("CRONITOR_INGEST_KEY", "legacy-ingest-key")
	t.Setenv("MONITORIO_INGEST_KEY", "new-ingest-key")
	t.Setenv("CRONITOR_INGEST_URL", "https://eu.cronitor.link")
	t.Setenv("MONITORIO_INGEST_URL", "https://eu.ingest.monitor.io")
	t.Setenv("CRONITOR_INGEST_TIMEOUT", "4")
	t.Setenv("MONITORIO_INGEST_TIMEOUT", "2")
	t.Setenv("CRONITOR_RELEASE", "0.9.0")
	t.Setenv("MONITORIO_RELEASE", "1.0.0")
	LoadEnv()
	t.Cleanup(func() { resetSettings() })

	if APIKey != "new-key" || APIVersion != "2025-11-28" || Environment != "new-env" || ConfigPath != "./monitorio.yaml" {
		t.Fatalf("MONITORIO_* should win over CRONITOR_*: got %q %q %q %q", APIKey, APIVersion, Environment, ConfigPath)
	}
	if Timeout != 15*time.Second {
		t.Fatalf("MONITORIO_TIMEOUT should win: want 15s, got %v", Timeout)
	}
	if IngestKey != "new-ingest-key" || IngestURL != "https://eu.ingest.monitor.io" || Release != "1.0.0" {
		t.Fatalf("MONITORIO_* ingest vars should win: got %q %q %q", IngestKey, IngestURL, Release)
	}
	if IngestTimeout != 2*time.Second {
		t.Fatalf("MONITORIO_INGEST_TIMEOUT should win: want 2s, got %v", IngestTimeout)
	}
}

func TestSettingsWritableInCode(t *testing.T) {
	t.Cleanup(func() { resetSettings() })
	APIKey = "code-key"
	Timeout = 2 * time.Second
	if APIKey != "code-key" || Timeout != 2*time.Second {
		t.Fatal("settings should be writable")
	}
}

func TestLoadEnvIngestDefaults(t *testing.T) {
	clearAllEnvVars(t)
	LoadEnv()
	if IngestKey != "" || Release != "" {
		t.Fatalf("expected no ingest key and no release, got %q %q", IngestKey, Release)
	}
	if IngestURL != "https://ingest.monitor.io" {
		t.Fatalf("default ingest url should be https://ingest.monitor.io, got %q", IngestURL)
	}
	if IngestTimeout != 5*time.Second {
		t.Fatalf("default ingest timeout should be 5s, got %v", IngestTimeout)
	}
	if !CaptureExceptions {
		t.Fatal("CaptureExceptions should default to true")
	}
}

func TestInvalidIngestTimeoutGivesTheDefault(t *testing.T) {
	t.Cleanup(func() { resetSettings() })
	clearAllEnvVars(t)
	captureLog(t)
	for _, raw := range []string{"abc", "0", "-3", "NaN", "Inf", "-Inf", "1e30", " "} {
		t.Setenv("MONITORIO_INGEST_TIMEOUT", raw)
		LoadEnv()
		if IngestTimeout != 5*time.Second {
			t.Errorf("MONITORIO_INGEST_TIMEOUT=%q: want 5s, got %v", raw, IngestTimeout)
		}
	}
	t.Setenv("MONITORIO_INGEST_TIMEOUT", "")
	for _, raw := range []string{"abc", "0", "-3"} {
		t.Setenv("CRONITOR_INGEST_TIMEOUT", raw)
		LoadEnv()
		if IngestTimeout != 5*time.Second {
			t.Errorf("CRONITOR_INGEST_TIMEOUT=%q: want 5s, got %v", raw, IngestTimeout)
		}
	}
	for _, set := range []time.Duration{0, -time.Second} {
		IngestTimeout = set
		if got := ingestTimeout(); got != 5*time.Second {
			t.Errorf("IngestTimeout=%v: want 5s in use, got %v", set, got)
		}
	}
}
