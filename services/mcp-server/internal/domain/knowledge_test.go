package domain

import (
	"reflect"
	"testing"
)

func TestSearchProductKnowledge(t *testing.T) {
	entries := []KnowledgeEntry{
		{
			Source: "product_faq.txt",
			Content: "Q: What is the battery life?\n" +
				"A: The battery lasts up to 8 hours.\n" +
				"\n" +
				"Q: Is it waterproof?\n" +
				"A: It has an IPX4 rating.",
		},
		{
			Source: "return_policy.txt",
			Content: "Items can be returned within 30 days of delivery.\n" +
				"Refunds are issued to the original payment method.",
		},
	}

	tests := []struct {
		name    string
		entries []KnowledgeEntry
		query   string
		want    []KnowledgeMatch
	}{
		{
			name:    "matches a single line in one entry",
			entries: entries,
			query:   "waterproof",
			want: []KnowledgeMatch{
				{Source: "product_faq.txt", Line: "Q: Is it waterproof?"},
			},
		},
		{
			name:    "is case-insensitive",
			entries: entries,
			query:   "BATTERY",
			want: []KnowledgeMatch{
				{Source: "product_faq.txt", Line: "Q: What is the battery life?"},
				{Source: "product_faq.txt", Line: "A: The battery lasts up to 8 hours."},
			},
		},
		{
			name:    "matches across multiple entries",
			entries: entries,
			query:   "return",
			want: []KnowledgeMatch{
				{Source: "return_policy.txt", Line: "Items can be returned within 30 days of delivery."},
			},
		},
		{
			name:    "matches multiple lines within the same entry",
			entries: entries,
			query:   "a:",
			want: []KnowledgeMatch{
				{Source: "product_faq.txt", Line: "A: The battery lasts up to 8 hours."},
				{Source: "product_faq.txt", Line: "A: It has an IPX4 rating."},
			},
		},
		{
			name:    "returns nil when nothing matches",
			entries: entries,
			query:   "spaceship",
			want:    nil,
		},
		{
			name:    "returns nil for an empty query",
			entries: entries,
			query:   "",
			want:    nil,
		},
		{
			name:    "returns nil for a whitespace-only query",
			entries: entries,
			query:   "   ",
			want:    nil,
		},
		{
			name:    "returns nil when there are no entries",
			entries: nil,
			query:   "battery",
			want:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SearchProductKnowledge(tt.entries, tt.query)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SearchProductKnowledge(%q) = %#v, want %#v", tt.query, got, tt.want)
			}
		})
	}
}
