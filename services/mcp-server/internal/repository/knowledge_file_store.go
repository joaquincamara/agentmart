// Package repository provides data access for the mcp-server. It knows how
// to load the product knowledge base from disk and has no knowledge of the
// MCP protocol or of how search results are used.
package repository

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joaquincamara/agentmart/services/mcp-server/internal/domain"
)

// KnowledgeFileStore loads product knowledge base entries from .txt files in
// a directory on disk. Each file becomes one domain.KnowledgeEntry, with
// Source set to the file name.
type KnowledgeFileStore struct {
	dir string
}

// NewKnowledgeFileStore creates a KnowledgeFileStore that reads .txt files
// from dir.
func NewKnowledgeFileStore(dir string) *KnowledgeFileStore {
	return &KnowledgeFileStore{dir: dir}
}

// LoadEntries reads every .txt file in the store's directory and returns one
// domain.KnowledgeEntry per file.
func (s *KnowledgeFileStore) LoadEntries() ([]domain.KnowledgeEntry, error) {
	files, err := filepath.Glob(filepath.Join(s.dir, "*.txt"))
	if err != nil {
		return nil, fmt.Errorf("listing knowledge base files in %q: %w", s.dir, err)
	}

	entries := make([]domain.KnowledgeEntry, 0, len(files))
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("reading knowledge base file %q: %w", file, err)
		}
		entries = append(entries, domain.KnowledgeEntry{
			Source:  filepath.Base(file),
			Content: string(content),
		})
	}
	return entries, nil
}
