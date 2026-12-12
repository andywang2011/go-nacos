// Package nacos provides a testable Nacos config client for downloading and watching remote YAML.
//
// Design constraints:
//   - Configuration via Config struct (no viper, no log.Fatal inside the library).
//   - NewClientWithAPI injects the config API for unit tests.
//   - The package never reads environment variables: callers build Config from their
//     own sources. LoadMetaFromYAML(path, namespace).Apply(cfg) fills data id, group
//     and timing from a local meta file.
package nacos
