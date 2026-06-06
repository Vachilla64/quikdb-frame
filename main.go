package main

import (
	"os"
	"github.com/Vachilla64/quikdb-frame/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
