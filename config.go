package nacos

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	// DefaultPollTime is the default interval between config polls.
	DefaultPollTime = 30 * time.Second
	// DefaultTimeout is the default timeout for Nacos requests.
	DefaultTimeout = 15 * time.Second
)

// Config holds Nacos connection and target config item settings.
type Config struct {
	Address     string
	Port        uint64
	Username    string
	Password    string
	NamespaceID string
	DataID      string
	Group       string
	PollTime    time.Duration
	Timeout     time.Duration
	// Scheme is the server URL scheme: "https" or "http". Empty means "https".
	// Plaintext "http" sends the username, password and the downloaded
	// configuration in clear text and must be requested explicitly.
	Scheme string
	// LoadCacheAtStart controls whether the Nacos SDK loads on-disk cache before
	// contacting the server. Default false (NotLoadCacheAtStart) so stale local
	// cache cannot override fresh remote config at process start.
	// GrpcPort is the server's gRPC port; 0 means Port+1000.
	GrpcPort uint64
	// TLSCAFile optionally names the CA that signed the server certificate.
	TLSCAFile        string
	LoadCacheAtStart bool
	// OnChangeError is invoked when a Watch onChange callback returns an error.
	// Optional; when nil, errors are still recorded on the Client via LastWatchError.
	OnChangeError func(err error)
}

// DefaultConfig returns library defaults for optional timing fields.
func DefaultConfig() Config {
	return Config{
		PollTime: DefaultPollTime,
		Timeout:  DefaultTimeout,
		Scheme:   "https",
	}
}

// ConfigDefault is an alias for DefaultConfig (naming consistency across go-* libs).
func ConfigDefault() Config { return DefaultConfig() }

// Validate checks required fields and applies defaults.
func (c *Config) Validate() error {
	if c.Address == "" || c.Port == 0 || c.Username == "" || c.Password == "" || c.NamespaceID == "" {
		return errors.New("nacos: address, port, username, password, and namespace_id are required")
	}
	if c.DataID == "" || c.Group == "" {
		return errors.New("nacos: data_id and group are required")
	}
	if c.PollTime <= 0 {
		c.PollTime = DefaultPollTime
	}
	if c.Timeout <= 0 {
		c.Timeout = DefaultTimeout
	}
	switch scheme := strings.ToLower(strings.TrimSpace(c.Scheme)); scheme {
	case "":
		c.Scheme = "https"
	case "https", "http":
		c.Scheme = scheme
	default:
		return fmt.Errorf("nacos: scheme must be %q or %q, got %q", "https", "http", c.Scheme)
	}
	return nil
}

func (c Config) String() string {
	return fmt.Sprintf("nacos.Config{Address:%q NamespaceID:%q DataID:%q Group:%q}", c.Address, c.NamespaceID, c.DataID, c.Group)
}
