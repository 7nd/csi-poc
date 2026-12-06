package main

import (
	"os"

	"kv-chunk-csi/internal/command"
)

func main() {
	os.Exit(command.Run("csi-dataplane", "Host block endpoints, local storage and replication.", os.Args[1:], os.Stdout, os.Stderr))
}
