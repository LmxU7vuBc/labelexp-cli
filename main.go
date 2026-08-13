package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("labelexp", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("out", "", "output CSV path")
	url := fs.String("url", "", "HTTP(S) JSONL source")
	timeout := fs.Duration("timeout", 15*time.Second, "HTTP timeout")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: labelexp data.jsonl --out review.csv")
		fs.PrintDefaults()
	}
	if err := fs.Parse(reorderArgs(args)); err != nil {
		return err
	}
	if *out == "" {
		return errors.New("--out is required")
	}
	input := fs.Arg(0)
	if input == "" && *url == "" {
		return errors.New("input path or --url is required")
	}
	if input != "" && *url != "" {
		return errors.New("provide either input path or --url, not both")
	}

	var source io.ReadCloser
	if *url != "" {
		body, err := fetchJSONL(*url, *timeout)
		if err != nil {
			return err
		}
		source = body
	} else {
		file, err := os.Open(input)
		if err != nil {
			return err
		}
		source = file
	}
	defer source.Close()

	records, problems, err := ReadRecords(source)
	if err != nil {
		return err
	}
	output, err := os.Create(*out)
	if err != nil {
		return err
	}
	defer output.Close()
	if err := WriteCSV(output, records); err != nil {
		return err
	}
	for _, problem := range problems {
		fmt.Fprintln(stderr, "skipped", problem)
	}
	fmt.Fprintln(stdout, "exported", len(records), "records to", *out)
	if len(problems) > 0 {
		return fmt.Errorf("completed with %d skipped lines", len(problems))
	}
	return nil
}

func fetchJSONL(url string, timeout time.Duration) (io.ReadCloser, error) {
	client := &http.Client{Timeout: timeout}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("source returned %s", resp.Status)
	}
	return resp.Body, nil
}

func reorderArgs(args []string) []string {
	needsValue := map[string]bool{
		"--out": true, "-out": true,
		"--url": true, "-url": true,
		"--timeout": true, "-timeout": true,
	}
	var flags []string
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flags = append(flags, arg)
			if !strings.Contains(arg, "=") && needsValue[arg] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		positional = append(positional, arg)
	}
	return append(flags, positional...)
}
