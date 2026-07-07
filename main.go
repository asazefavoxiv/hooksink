package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "hooksink: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("hooksink", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "inbox", "directory that holds append-only payload files")
	maxBytes := fs.Int64("max-bytes", 1<<20, "rotate once the active file passes this many bytes")
	quiet := fs.Bool("quiet", false, "suppress the summary line on exit")
	if err := fs.Parse(args); err != nil {
		return err
	}
	sink, err := NewSink(*dir, *maxBytes)
	if err != nil {
		return err
	}
	defer sink.Close()
	if err := sink.Consume(stdin); err != nil {
		return err
	}
	if *quiet {
		return nil
	}
	path, size, records := sink.Stats()
	fmt.Fprintf(stdout, "%d records, %d bytes in %s\n", records, size, path)
	return nil
}
