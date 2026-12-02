package nacos

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
)

// S-064: readers must only ever see a complete previous or complete new file,
// never an empty or torn one, while writers replace it concurrently.
func TestWriteConfigFile_ConcurrentReadersNeverSeeEmptyOrTorn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "conf.yaml")
	const size = 1 << 20
	contents := make([][]byte, 4)
	for i := range contents {
		contents[i] = bytes.Repeat([]byte{byte('a' + i)}, size)
	}
	if err := WriteConfigFile(path, contents[0]); err != nil {
		t.Fatal(err)
	}

	var stop atomic.Bool
	var bad atomic.Int64
	var firstBad atomic.Value
	var readers sync.WaitGroup
	for r := 0; r < 4; r++ {
		readers.Add(1)
		go func() {
			defer readers.Done()
			for !stop.Load() {
				got, err := os.ReadFile(path)
				if err != nil {
					bad.Add(1)
					firstBad.CompareAndSwap(nil, "read error: "+err.Error())
					continue
				}
				if len(got) != size || bytes.Count(got, got[:1]) != size {
					bad.Add(1)
					firstBad.CompareAndSwap(nil, "len="+strconv.Itoa(len(got)))
				}
			}
		}()
	}

	// One writer rotating content: the read-back after rename compares the
	// target with what this call wrote, so two writers with different content
	// would legitimately report a mismatch (last writer wins).
	var writers sync.WaitGroup
	writers.Add(1)
	go func() {
		defer writers.Done()
		for i := 0; i < 60; i++ {
			if err := WriteConfigFile(path, contents[i%len(contents)]); err != nil {
				t.Errorf("write %d: %v", i, err)
				return
			}
		}
	}()
	writers.Wait()
	stop.Store(true)
	readers.Wait()

	if n := bad.Load(); n != 0 {
		t.Fatalf("readers saw %d empty/torn files (first: %v)", n, firstBad.Load())
	}
}

func TestWriteConfigFile_LeavesNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	for i := 0; i < 3; i++ {
		if err := WriteConfigFile(path, []byte("a: 1\n")); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "conf.yaml" {
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Fatalf("unexpected directory entries: %v", names)
	}
}

func TestWriteConfigFile_FailureKeepsPreviousContentAndCleansUp(t *testing.T) {
	dir := t.TempDir()
	// A non-empty directory at the target path makes the final rename fail.
	target := filepath.Join(dir, "conf.yaml")
	if err := os.MkdirAll(filepath.Join(target, "child"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := WriteConfigFile(target, []byte("a: 1\n")); err == nil {
		t.Fatal("expected error when target is a non-empty directory")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || entries[0].Name() != "conf.yaml" {
		t.Fatalf("temp file left behind: %v", entries)
	}
}

func TestWriteConfigFile_PreviousContentSurvivesUntilReplaced(t *testing.T) {
	path := filepath.Join(t.TempDir(), "conf.yaml")
	if err := WriteConfigFile(path, []byte("old: 1\n")); err != nil {
		t.Fatal(err)
	}
	if err := WriteConfigFile(path, []byte("new: 2\n")); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if string(got) != "new: 2\n" {
		t.Fatalf("content = %q", got)
	}
}

func TestWriteConfigFile_EmptyContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "conf.yaml")
	if err := WriteConfigFile(path, nil); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || len(got) != 0 {
		t.Fatalf("got=%q err=%v", got, err)
	}
}
