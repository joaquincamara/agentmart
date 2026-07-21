// Package domain holds the business logic for searching AgentMart's product
// knowledge base. It has no dependency on the MCP protocol or the file
// system: it operates purely on the types defined here, which makes it
// straightforward to unit test.
package domain

import "strings"

// KnowledgeEntry is a single document in the product knowledge base, such as
// a product FAQ or a store policy.
type KnowledgeEntry struct {
	// Source identifies where the entry came from (e.g. a file name), so a
	// match can be attributed back to it.
	Source string
	// Content is the entry's full text.
	Content string
}

// KnowledgeMatch is a single line of a KnowledgeEntry that matched a search
// query.
type KnowledgeMatch struct {
	Source string
	Line   string
}

// SearchProductKnowledge searches entries for lines containing query,
// case-insensitively, and returns one KnowledgeMatch per matching line.
// Blank lines are never matched. An empty query matches nothing, since it
// would otherwise return every line of every entry.
func SearchProductKnowledge(entries []KnowledgeEntry, query string) []KnowledgeMatch {
	trimmedQuery := strings.TrimSpace(query)
	if trimmedQuery == "" {
		return nil
	}
	lowerQuery := strings.ToLower(trimmedQuery)

	var matches []KnowledgeMatch
	for _, entry := range entries {
		for _, line := range strings.Split(entry.Content, "\n") {
			trimmedLine := strings.TrimSpace(line)
			if trimmedLine == "" {
				continue
			}
			if strings.Contains(strings.ToLower(trimmedLine), lowerQuery) {
				matches = append(matches, KnowledgeMatch{Source: entry.Source, Line: trimmedLine})
			}
		}
	}
	return matches
}
