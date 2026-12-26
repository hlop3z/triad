// Command tally is the entry point. It reads flags, prints, and picks the exit code.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/hlop3z/triad/examples/go/tally/internal/words"
)

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("tally", flag.ContinueOnError)
	limit := flags.Int("limit", 10, "how many words to print")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New("usage: tally [-limit N] PATH")
	}

	file, err := os.Open(flags.Arg(0))
	if err != nil {
		return err
	}
	defer file.Close()

	counts, err := words.Top(file, *limit)
	if err != nil {
		return err
	}
	for _, count := range counts {
		fmt.Fprintf(out, "%5d %s\n", count.N, count.Word)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "tally:", err)
		os.Exit(1)
	}
}
