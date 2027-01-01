package main

import (
	"fmt"
	"io"
	"os"
)

const version = "0.1"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		if err := printHelp(stdout); err != nil {
			fmt.Fprintf(stderr, "Error: output failed: %s\n", safeProcessText(err.Error()))
			return 1
		}
		return 0
	}

	switch args[0] {
	case "version", "--version":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "Error: unexpected arguments")
			return 2
		}

		if _, err := fmt.Fprintf(stdout, "AgentToolKit %s\n", version); err != nil {
			fmt.Fprintf(stderr, "Error: output failed: %s\n", safeProcessText(err.Error()))
			return 1
		}
		return 0

	case "help", "--help", "-h":
		if err := printHelp(stdout); err != nil {
			fmt.Fprintf(stderr, "Error: output failed: %s\n", safeProcessText(err.Error()))
			return 1
		}
		return 0

	case "system-probe":
		return runSystemProbe(args[1:], stdout, stderr)
	case "process-probe":
		return runProcessProbe(args[1:], stdout, stderr)
	case "session-health":
		return runSessionHealth(args[1:], stdout, stderr)
	case "telemetry":
		return runTelemetry(args[1:], stdout, stderr)

	default:
		fmt.Fprintf(stderr, "Error: unknown command %q\n", args[0])
		return 2
	}
}

func printHelp(w io.Writer) error {
	_, err := fmt.Fprint(w,
		"AgentToolKit "+version+"\n"+
			"A native component of AgentFoundry\n"+
			"\n"+
			"Usage:\n"+
			"  atk <command>\n"+
			"\n"+
			"Commands:\n"+
			"  version       Display version information\n"+
			"  help          Display available commands\n"+
			"  system-probe  Collect read-only system information\n"+
			"  process-probe Collect read-only process information\n"+
			"  session-health Collect read-only session observations\n"+
			"  telemetry     Collect read-only historical telemetry\n",
	)
	return err
}
