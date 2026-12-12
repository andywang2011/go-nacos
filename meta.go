package nacos

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Meta holds data_id/group resolved from a local nacos meta YAML file.
type Meta struct {
	DataID   string
	Group    string
	PollTime time.Duration
	Timeout  time.Duration
}

// LoadMetaFromYAML reads namespace-specific keys from a nacos meta file.
func LoadMetaFromYAML(path, namespace string) (Meta, error) {
	if namespace == "" {
		return Meta{}, fmt.Errorf("nacos: namespace is required")
	}
	data, err := os.ReadFile(path) //nolint:gosec // G304: path is the caller-chosen meta file
	if err != nil {
		return Meta{}, fmt.Errorf("nacos: read meta file %q: %w", path, err)
	}
	var root map[string]any
	if err := yaml.Unmarshal(data, &root); err != nil {
		return Meta{}, fmt.Errorf("nacos: parse meta yaml: %w", err)
	}
	ns, ok := root[namespace].(map[string]any)
	if !ok {
		return Meta{}, fmt.Errorf("nacos: namespace %q not found in %q", namespace, path)
	}
	meta := Meta{
		DataID: getString(ns, "data_id"),
		Group:  getString(ns, "group"),
	}
	if meta.DataID == "" || meta.Group == "" {
		return Meta{}, fmt.Errorf("nacos: data_id and group required for namespace %q", namespace)
	}
	if v := getString(ns, "poll_time"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Meta{}, fmt.Errorf("nacos: invalid poll_time: %w", err)
		}
		meta.PollTime = d
	}
	if v := getString(ns, "timeout"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Meta{}, fmt.Errorf("nacos: invalid timeout: %w", err)
		}
		meta.Timeout = d
	}
	return meta, nil
}

// Apply returns a copy of cfg with the data id, group and timing fields taken
// from the meta file. Connection settings (address, credentials, scheme, CA)
// stay the caller's: this package never reads environment variables.
func (m Meta) Apply(cfg Config) Config {
	cfg.DataID = m.DataID
	cfg.Group = m.Group
	cfg.PollTime = m.PollTime
	cfg.Timeout = m.Timeout
	return cfg
}

func getString(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	default:
		return fmt.Sprint(t)
	}
}
