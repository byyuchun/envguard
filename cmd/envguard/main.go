package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/byyuchun/envguard"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "check" {
		fmt.Fprintln(stderr, "Usage: envguard check NAME [NAME ...]")
		return 2
	}
	args = args[1:]
	flags := flag.NewFlagSet("envguard check", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: envguard check NAME [NAME ...]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() == 0 {
		flags.Usage()
		return 2
	}

	violations := envguard.ValidateRequired(flags.Args(), os.LookupEnv)
	if len(violations) > 0 {
		for _, violation := range violations {
			fmt.Fprintln(stderr, violation)
		}
		return 1
	}
	fmt.Fprintf(stdout, "validated %d environment variable(s)\n", len(unique(flags.Args())))
	return 0
}

func unique(values []string) map[string]struct{} {
	result := make(map[string]struct{}, len(values))
	for _, value := range values {
		result[value] = struct{}{}
	}
	return result
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
