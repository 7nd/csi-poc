// Package command defines the common CLI for the three starter binaries.
package command

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

// Run parses the starter CLI and returns the process exit status.
func Run(name, description string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(stderr)
	showVersion := flags.Bool("version", false, "print the project and component name")
	flags.Usage = func() {
		fmt.Fprintf(stderr, "Usage: %s [flags]\n\n%s\n\n", name, description)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "%s: unexpected argument %q\n", name, flags.Arg(0))
		return 2
	}
	if *showVersion {
		fmt.Fprintf(stdout, "kv-chunk-csi %s (scaffold)\n", name)
		return 0
	}
	fmt.Fprintf(stderr, "%s: service startup is not implemented\n", name)
	return 1
}
