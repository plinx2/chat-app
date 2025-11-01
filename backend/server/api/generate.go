//go:build generate
// +build generate

//go:generate go run ./generate.go
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/plinx2/chat-app/server/api"
)

func main() {
	server := api.Server{}
	b, err := json.MarshalIndent(server.OpenAPI(), "", "  ")
	if err != nil {
		log.Fatalf("Failed to marshal OpenAPI: %v", err)
	}

	wd, err := os.Getwd()
	if err != nil {
		log.Fatalf("Failed to get working directory: %v", err)
	}
	mod := filepath.Dir(filepath.Dir(wd))

	path := filepath.Join(mod, "openapi.json")
	err = os.WriteFile(path, b, 0644)
	if err != nil {
		log.Fatalf("Failed to write OpenAPI: %v", err)
	}

	fmt.Println("OpenAPI written to", path)
}
