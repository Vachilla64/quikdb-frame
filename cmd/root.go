package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

const version = "1.0.0"

var rootCmd = &cobra.Command{
	Use:   "quikdb-frame",
	Short: "QuikDB Frame — hyper-optimized web framework scaffold & converter",
	Long: `quikdb-frame is a CLI tool purpose-built for QuikDB's distributed edge
container architecture. It generates ultra-lean Go/Fiber web applications
that fit inside scratch Docker images (<15MB) with sub-200ms cold starts.`,
	Version: version,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(banner())
		cmd.Help()
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func banner() string {
	return `
 ╔══════════════════════════════════════════════════╗
 ║            quikdb-frame v` + version + `                 ║
 ║   Hyper-Optimized Edge Container Framework       ║
 ║   Docker < 15MB │ RAM < 10MB │ Cold Start < 200ms║
 ╚══════════════════════════════════════════════════╝`
}
