package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestConsumeStream(t *testing.T) {
	dir := t.TempDir()
	sink, err := NewSink(dir, 4096)
	if err != nil {
		t.Fatalf("new sink: %v", err)
	}
	input := strings.NewReader("{\"id\":1}\n\n{\"id\":2}\n")
	if err := sink.Consume(input); err != nil {
		t.Fatalf("consume: %v", err)
	}
	if err := sink.Close(); err != nil {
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
