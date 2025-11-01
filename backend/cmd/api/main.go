package main

import (
	"context"
	"fmt"
	"log"
	"os"
)

var usage = `Usage:
  api <command> [options]

Commands:
  server - Start the API server
  mcp - Start the MCP server
  migrate - Run database migrations
`

func main() {
	ctx := context.Background()
	args := os.Args[1:]

	cmd := "server"
	if len(args) > 0 {
		cmd = args[0]
	}

	switch cmd {
	case "server":
		api, err := InitializeAPI(ctx)
		if err != nil {
			log.Fatalf("Failed to initialize server: %v", err)
		}
		api.Run()
	case "mcp":
		mcp, err := InitializeMCP(ctx)
		if err != nil {
			log.Fatalf("Failed to initialize MCP: %v", err)
		}
		mcp.Run(ctx)
	case "migrate":
		cli := provideEntClient()
		if err := cli.Schema.Create(ctx); err != nil {
			log.Fatalf("Failed to create schema: %v", err)
		}
		fmt.Println("Database schema created successfully")
	default:
		fmt.Println(usage)
		os.Exit(1)
	}
}
