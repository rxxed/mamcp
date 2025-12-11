package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/mark3labs/mcp-go/server"
	"github.com/rxxed/mamcp/internal/mcpserver"
)

func main() {
	err := godotenv.Load("/home/maia/work/mamcp/.env")
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning: no .env file found in current directory")
	}

	envVars := []string{"MAM_COOKIE", "QBITTORRENT_URL", "QBITTORRENT_USER", "QBITTORRENT_PASS"}
	for _, variable := range envVars {
		if os.Getenv(variable) == "" {
			fmt.Fprintf(os.Stderr, "warning: %s not found in environment\n", variable)
		}
	}

	s := mcpserver.CreateServer()

	if err := server.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
