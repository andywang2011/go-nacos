package nacos

import "testing"

func TestConfig_Validate(t *testing.T) {
	cfg := Config{
		Address: "127.0.0.1", Port: 8848, Username: "u", Password: "p",
		NamespaceID: "ns", DataID: "d", Group: "g",
	}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	if cfg.PollTime != DefaultPollTime {
		t.Errorf("PollTime = %v", cfg.PollTime)
	}
}

func TestConfig_Validate_MissingFields(t *testing.T) {
	var cfg Config
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error")
	}
}

func TestShouldSkip(t *testing.T) {
	t.Setenv(EnvSkip, "")
	if ShouldSkip("Y") != true {
		t.Error("flag Y should skip")
	}
	t.Setenv(EnvSkip, "Y")
	if ShouldSkip("N") != true {
		t.Error("env Y should skip")
	}
}

func schemeTestConfig() Config {
	return Config{
		Address: "127.0.0.1", Port: 8848, Username: "u", Password: "p",
		NamespaceID: "ns", DataID: "d", Group: "g",
	}
}

// S-063: an empty Scheme must resolve to https, never to plaintext http.
func TestConfig_Validate_EmptySchemeDefaultsToHTTPS(t *testing.T) {
	cfg := schemeTestConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	if cfg.Scheme != "https" {
		t.Fatalf("Scheme = %q, want https", cfg.Scheme)
	}
}

func TestDefaultConfig_SchemeIsHTTPS(t *testing.T) {
	if got := DefaultConfig().Scheme; got != "https" {
		t.Fatalf("DefaultConfig().Scheme = %q, want https", got)
	}
	if got := ConfigDefault().Scheme; got != "https" {
		t.Fatalf("ConfigDefault().Scheme = %q, want https", got)
	}
}

func TestConfig_Validate_ExplicitHTTPAllowed(t *testing.T) {
	cfg := schemeTestConfig()
	cfg.Scheme = "http"
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	if cfg.Scheme != "http" {
		t.Fatalf("Scheme = %q", cfg.Scheme)
	}
}

func TestConfig_Validate_SchemeNormalizedAndChecked(t *testing.T) {
	cfg := schemeTestConfig()
	cfg.Scheme = " HTTPS "
	if err := cfg.Validate(); err != nil || cfg.Scheme != "https" {
		t.Fatalf("err=%v scheme=%q", err, cfg.Scheme)
	}
	for _, bad := range []string{"ftp", "ws", "https://", "http://evil"} {
		cfg := schemeTestConfig()
		cfg.Scheme = bad
		if err := cfg.Validate(); err == nil {
			t.Errorf("scheme %q must be rejected", bad)
		}
	}
}
