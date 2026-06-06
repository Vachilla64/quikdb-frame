package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"github.com/Vachilla64/quikdb-frame/internal/templates"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init [directory]",
	Short: "Scaffold a new QuikDB-optimized Go/Fiber application",
	Long: `Generates a complete, deployment-ready Go web application using Fiber.
The generated app targets:
  • Docker image < 15MB (scratch-based)
  • Idle RAM < 10MB
  • Cold start < 200ms
  • Includes health check, WebSocket, middleware, and env config.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	targetDir := "."
	if len(args) > 0 {
		targetDir = args[0]
	}

	absDir, err := filepath.Abs(targetDir)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	fmt.Println(banner())
	fmt.Printf("\n⚡ Scaffolding QuikDB-Frame application in: %s\n\n", absDir)

	if err := os.MkdirAll(absDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	files := map[string]string{
		"server.go":   templates.ServerTemplate,
		"Dockerfile":  templates.DockerfileTemplate,
		"quikdb.json": templates.QuikDBJSONTemplate,
	}

	for name, content := range files {
		fpath := filepath.Join(absDir, name)
		if err := os.WriteFile(fpath, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write %s: %w", name, err)
		}
		fmt.Printf("  ✅ Created %s\n", name)
	}

	fmt.Println("\n────────────────────────────────────────────")
	fmt.Println("📊 Estimated Deployment Metrics:")
	fmt.Println("   Docker Image:  ~8-12 MB (scratch)")
	fmt.Println("   Idle RAM:      ~4-8 MB")
	fmt.Println("   Cold Start:    ~50-150 ms")
	fmt.Println("   Architecture:  linux/amd64")
	fmt.Println("────────────────────────────────────────────")
	fmt.Println("\n🚀 Next steps:")
	fmt.Printf("   cd %s\n", absDir)
	fmt.Println("   go mod init app && go mod tidy")
	fmt.Println("   go run server.go")
	fmt.Println("\n   Or build the Docker image:")
	fmt.Println("   docker build -t quikdb-app .")
	fmt.Println("   docker run -p 3000:3000 -e PORT=3000 quikdb-app")

	return nil
}
