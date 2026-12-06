package main

import (
	"os"

	"kv-chunk-csi/internal/command"
)

func main() {
	os.Exit(command.Run("csi-node", "CSI node service and host publication reconciliation.", os.Args[1:], os.Stdout, os.Stderr))
}
