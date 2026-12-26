package main

import (
	"bufio"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

func countLevels(path string) (map[string]int, error) {
	log, err := os.Open(path)
	if err != nil {
		return nil, err // already names the path
	}
	defer log.Close()

	counts := make(map[string]int)
	scanner := bufio.NewScanner(log) // stops with an error on lines over 64 KB
	for scanner.Scan() {             // one line in memory at a time
		level, _, _ := strings.Cut(scanner.Text(), " ")
		counts[level]++
	}
	return counts, scanner.Err() // the loop also ends when reading fails
}

func writeReport(path string, counts map[string]int) (err error) {
	report, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, report.Close()) }()

	out := bufio.NewWriter(report)
	for _, level := range slices.Sorted(maps.Keys(counts)) {
		fmt.Fprintf(out, "%s,%d\n", level, counts[level])
	}
	return out.Flush() // reports any earlier write error too
}

func run(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: files LOG REPORT")
	}
	counts, err := countLevels(args[0])
	if err != nil {
		return err
	}
	return writeReport(args[1], counts)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
