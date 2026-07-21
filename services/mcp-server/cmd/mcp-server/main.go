// Command mcp-server runs AgentMart's MCP server over stdio. It wires the
// knowledge base repository to the search_product_knowledge tool and hands
// control to the MCP SDK's stdio transport.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/joaquincamara/agentmart/services/mcp-server/internal/handler"
	"github.com/joaquincamara/agentmart/services/mcp-server/internal/repository"
)

func main() {
	knowledgeDir := flag.String("knowledge-dir", "knowledgebase", "directory containing the product knowledge base .txt files")
	flag.Parse()

	if err := run(*knowledgeDir); err != nil {
		log.Fatal(err)
	}
}

func run(knowledgeDir string) error {
	store := repository.NewKnowledgeFileStore(knowledgeDir)
	entries, err := store.LoadEntries()
	if err != nil {
		return fmt.Errorf("loading product knowledge base: %w", err)
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "agentmart-mcp-server", Version: "v0.1.0"}, nil)
	handler.NewKnowledgeTool(entries).Register(server)

	return server.Run(context.Background(), &mcp.StdioTransport{})
}
