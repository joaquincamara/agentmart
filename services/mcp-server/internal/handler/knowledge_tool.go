// Package handler adapts AgentMart's domain logic to the MCP protocol. It is
// a thin translation layer: it decodes tool call input, delegates to
// internal/domain for the actual search, and encodes the result back into an
// MCP tool result. It contains no business logic of its own.
package handler

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/joaquincamara/agentmart/services/mcp-server/internal/domain"
)

// SearchProductKnowledgeInput is the input schema for the
// search_product_knowledge tool.
type SearchProductKnowledgeInput struct {
	Query string `json:"query" jsonschema:"text to search for in the product FAQ and store policy knowledge base"`
}

// SearchProductKnowledgeOutput is the output schema for the
// search_product_knowledge tool.
type SearchProductKnowledgeOutput struct {
	Matches []KnowledgeMatchOutput `json:"matches"`
}

// KnowledgeMatchOutput is a single search hit returned to the MCP client.
type KnowledgeMatchOutput struct {
	Source string `json:"source" jsonschema:"name of the knowledge base file the match came from"`
	Line   string `json:"line" jsonschema:"the matching line of text"`
}

// KnowledgeTool exposes AgentMart's product knowledge base as an MCP tool.
type KnowledgeTool struct {
	entries []domain.KnowledgeEntry
}

// NewKnowledgeTool creates a KnowledgeTool that searches the given entries.
func NewKnowledgeTool(entries []domain.KnowledgeEntry) *KnowledgeTool {
	return &KnowledgeTool{entries: entries}
}

// Register adds the search_product_knowledge tool to server.
func (t *KnowledgeTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "search_product_knowledge",
		Description: "Search AgentMart's product FAQ and store policy knowledge base for text matching a query.",
	}, t.searchProductKnowledge)
}

func (t *KnowledgeTool) searchProductKnowledge(
	_ context.Context,
	_ *mcp.CallToolRequest,
	input SearchProductKnowledgeInput,
) (*mcp.CallToolResult, SearchProductKnowledgeOutput, error) {
	matches := domain.SearchProductKnowledge(t.entries, input.Query)

	output := SearchProductKnowledgeOutput{Matches: make([]KnowledgeMatchOutput, len(matches))}
	for i, match := range matches {
		output.Matches[i] = KnowledgeMatchOutput{Source: match.Source, Line: match.Line}
	}

	summary := fmt.Sprintf("Found %d match(es) for %q.", len(matches), input.Query)
	result := &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: summary}},
	}
	return result, output, nil
}
