package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	filePrefix = "payload-"
	fileSuffix = ".log"
	fileMode   = 0o644
	dirMode    = 0o755
)

// Sink appends webhook payloads to numbered files in one directory and
// rotates to the next file once the active one passes its byte budget.
type Sink struct {
	dir      string
	maxBytes int64
	file     *os.File
	size     int64
	seq      int
	records  int
}

// NewSink prepares dir and resumes the newest file when it still has room.
func NewSink(dir string, maxBytes int64) (*Sink, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("sink directory is required")
	}
	if maxBytes <= 0 {
		return nil, fmt.Errorf("max bytes must be positive, got %d", maxBytes)
	}
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return nil, fmt.Errorf("create %s: %w", dir, err)
	}
	s := &Sink{dir: dir, maxBytes: maxBytes}
	if err := s.resume(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Sink) resume() error {
	seq, err := s.highestSeq()
	if err != nil {
		return err
	}
	if seq == 0 {
		return s.open(1)
	}
	if err := s.open(seq); err != nil {
		return err
	}
	if s.size >= s.maxBytes {
		return s.rotate()
	}
	return nil
}

func (s *Sink) open(seq int) error {
	f, err := os.OpenFile(s.pathFor(seq), os.O_CREATE|os.O_APPEND|os.O_WRONLY, fileMode)
	if err != nil {
		return fmt.Errorf("open sink file: %w", err)
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return fmt.Errorf("stat sink file: %w", err)
	}
	s.file = f
	s.size = info.Size()
	s.seq = seq
	return nil
}

func (s *Sink) rotate() error {
	if s.file != nil {
		if err := s.file.Close(); err != nil {
			return fmt.Errorf("close sink file: %w", err)
		}
		s.file = nil
	}
	return s.open(s.seq + 1)
}

// Write stores one payload as a single JSON string line and rotates first
// when the record would push the active file past maxBytes.
func (s *Sink) Write(payload []byte) error {
	record, err := json.Marshal(strings.TrimRight(string(payload), "\r\n"))
	if err != nil {
		return fmt.Errorf("encode payload: %w", err)
	}
	record = append(record, '\n')
	if s.size > 0 && s.size+int64(len(record)) > s.maxBytes {
		if err := s.rotate(); err != nil {
			return err
		}
	}
	n, err := s.file.Write(record)
	s.size += int64(n)
	if err != nil {
		return fmt.Errorf("append payload: %w", err)
	}
	s.records++
	return nil
}

// Consume streams newline separated payloads from r into the sink.
func (s *Sink) Consume(r io.Reader) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if err := s.Write([]byte(line)); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read input: %w", err)
	}
	return nil
}

// Close releases the active file handle.
func (s *Sink) Close() error {
	if s.file == nil {
		return nil
	}
	err := s.file.Close()
	s.file = nil
	return err
}

// Stats reports the active file path, its size and the record count.
func (s *Sink) Stats() (string, int64, int) {
	return s.pathFor(s.seq), s.size, s.records
}

func (s *Sink) pathFor(seq int) string {
	return filepath.Join(s.dir, fmt.Sprintf("%s%04d%s", filePrefix, seq, fileSuffix))
}

func (s *Sink) highestSeq() (int, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return 0, fmt.Errorf("read %s: %w", s.dir, err)
	}
	highest := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, filePrefix) || !strings.HasSuffix(name, fileSuffix) {
			continue
		}
		raw := strings.TrimSuffix(strings.TrimPrefix(name, filePrefix), fileSuffix)
		seq, err := strconv.Atoi(raw)
		if err != nil {
			continue
		}
		if seq > highest {
			highest = seq
		}
	}
	return highest, nil
}
