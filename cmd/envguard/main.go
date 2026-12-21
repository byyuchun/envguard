package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/byyuchun/envguard"
)

func usage(stderr io.Writer) {
	fmt.Fprintln(stderr, "Usage:")
	fmt.Fprintln(stderr, "  envguard check NAME [NAME ...]")
	fmt.Fprintln(stderr, "  envguard validate --config envguard.json")
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}
	switch args[0] {
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "validate":
		return runValidate(args[1:], stdout, stderr)
	default:
		usage(stderr)
		return 2
	}
}

func runCheck(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("envguard check", flag.ContinueOnError)
	flags.SetOutput(stderr)
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() == 0 {
		usage(stderr)
		return 2
	}

	violations := envguard.ValidateRequired(flags.Args(), os.LookupEnv)
	if reportViolations(violations, stderr) {
		return 1
	}
	fmt.Fprintf(stdout, "validated %d environment variable(s)\n", len(unique(flags.Args())))
	return 0
}

func runValidate(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("envguard validate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	configPath := flags.String("config", "", "path to a JSON environment contract")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *configPath == "" || flags.NArg() != 0 {
		usage(stderr)
		return 2
	}

	config, err := os.Open(*configPath)
	if err != nil {
		fmt.Fprintf(stderr, "envguard: open contract: %v\n", err)
		return 2
	}
	defer config.Close()
	spec, err := envguard.DecodeSpec(config)
	if err != nil {
		fmt.Fprintf(stderr, "envguard: %v\n", err)
		return 2
	}
	violations := envguard.Validate(spec, os.LookupEnv)
	if reportViolations(violations, stderr) {
		return 1
	}
	fmt.Fprintf(stdout, "validated %d contract variable(s)\n", len(spec.Variables))
	return 0
}

func reportViolations(violations []envguard.Violation, stderr io.Writer) bool {
	for _, violation := range violations {
		fmt.Fprintln(stderr, violation)
	}
	return len(violations) > 0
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
