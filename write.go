package nacos

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

// WriteConfigFile atomically replaces path with content and verifies the content after
// read-back.
//
// The content is written to a temporary file in the same directory, flushed to
// disk (fsync), and renamed over path, so a concurrent reader (for example a
// viper file watcher) sees either the complete previous file or the complete
// new one, never an empty or partial file. The file mode is 0600. The read-back
// happens after the rename; if another writer replaced the file with different
// content in between, the comparison reports a mismatch (last writer wins).
func WriteConfigFile(path string, content []byte) error {
	if err := replaceFile(path, content); err != nil {
		return fmt.Errorf("nacos: write config: %w", err)
	}
	readBack, err := os.ReadFile(path) //nolint:gosec // G304: path is the caller-chosen config file
	if err != nil {
		return fmt.Errorf("nacos: read back config: %w", err)
	}
	if !bytes.Equal(content, readBack) {
		return fmt.Errorf("nacos: config content mismatch after write")
	}
	return nil
}

// replaceFile writes content to a sibling temp file and renames it over path.
func replaceFile(path string, content []byte) (err error) {
	dir, base := filepath.Split(path)
	if dir == "" {
		dir = "."
	}
	tmp, err := os.CreateTemp(dir, base+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
		}
	}()

	// CreateTemp already uses 0600; chmod keeps that explicit on every platform.
	if err = tmp.Chmod(0o600); err != nil {
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if _, err = tmp.Write(content); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}
	if err = tmp.Sync(); err != nil {
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err = os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("rename temp file: %w", err)
	}
	syncDir(dir)
	return nil
}

// syncDir flushes the directory entry so the rename survives a crash. It is
// best effort: some platforms cannot fsync a directory.
func syncDir(dir string) {
	d, err := os.Open(dir) //nolint:gosec // G304: dir is the parent of the caller-chosen config file
	if err != nil {
		return
	}
	_ = d.Sync()
	_ = d.Close()
}
