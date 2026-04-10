package main

import (
	"context"
	"log"

	"github.com/sipeed/picoclaw/pkg/integrations/jobber/mcpserver"
)

func main() {
	if err := mcpserver.RunStdio(context.Background(), mcpserver.LoadConfigFromEnv()); err != nil {
		log.Fatalf("jobber-mcp: server exited: %v", err)
	}
}
