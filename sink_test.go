package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readLines(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}

func sinkFiles(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), fileSuffix) {
			names = append(names, entry.Name())
		}
	}
	return names
}

func TestWriteRotation(t *testing.T) {
	cases := []struct {
		name     string
		maxBytes int64
		payloads []string
		wantFile int
	}{
		{
			name:     "roomy budget keeps one file",
			maxBytes: 4096,
			payloads: []string{`{"id":1}`, `{"id":2}`},
			wantFile: 1,
		},
		{
			name:     "tiny budget rotates per record",
			maxBytes: 8,
			payloads: []string{`{"id":1}`, `{"id":2}`, `{"id":3}`},
			wantFile: 3,
		},
		{
			name:     "multiline payload stays one record",
			maxBytes: 4096,
			payloads: []string{"{\n\"id\":1\n}"},
			wantFile: 1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			sink, err := NewSink(dir, tc.maxBytes)
			if err != nil {
				t.Fatalf("new sink: %v", err)
			}
			for _, payload := range tc.payloads {
				if err := sink.Write([]byte(payload)); err != nil {
					t.Fatalf("write: %v", err)
				}
			}
			if err := sink.Close(); err != nil {
				t.Fatalf("close: %v", err)
			}

			files := sinkFiles(t, dir)
			if len(files) != tc.wantFile {
				t.Fatalf("files = %d (%v), want %d", len(files), files, tc.wantFile)
			}
			total := 0
			for _, name := range files {
				lines := readLines(t, filepath.Join(dir, name))
				total += len(lines)
				for _, line := range lines {
					if !strings.HasPrefix(line, "\"") || !strings.HasSuffix(line, "\"") {
						t.Fatalf("record %q is not a JSON string", line)
					}
				}
			}
			if total != len(tc.payloads) {
				t.Fatalf("records = %d, want %d", total, len(tc.payloads))
			}
		})
	}
}

func TestResumeAppends(t *testing.T) {
	dir := t.TempDir()
	first, err := NewSink(dir, 4096)
	if err != nil {
		t.Fatalf("first sink: %v", err)
	}
	if err := first.Write([]byte(`{"id":1}`)); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	second, err := NewSink(dir, 4096)
	if err != nil {
		t.Fatalf("second sink: %v", err)
	}
	if err := second.Write([]byte(`{"id":2}`)); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := second.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	files := sinkFiles(t, dir)
	if len(files) != 1 {
		t.Fatalf("files = %v, want one", files)
	}
	if got := len(readLines(t, filepath.Join(dir, files[0]))); got != 2 {
		t.Fatalf("records = %d, want 2", got)
	}
}

func TestNewSinkRejectsBadBudget(t *testing.T) {
	for _, maxBytes := range []int64{0, -5} {
		if _, err := NewSink(t.TempDir(), maxBytes); err == nil {
			t.Fatalf("maxBytes %d: expected error", maxBytes)
		}
	}
}
