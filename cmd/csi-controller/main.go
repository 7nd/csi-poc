package main

import (
	"os"

	"kv-chunk-csi/internal/command"
)

func main() {
	os.Exit(command.Run("csi-controller", "CSI controller and volume placement reconciliation.", os.Args[1:], os.Stdout, os.Stderr))
}
