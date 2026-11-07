package mcp

import (
	"slices"
	"sort"
	"strings"
)

const (
	defaultSearchLimit = 10
	maximumSearchLimit = 20
)

type SearchInput struct {
	Query  string `json:"query,omitempty"`
	Entity string `json:"entity,omitempty"`
	Action string `json:"action,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}

type SearchResult struct {
	Operation string `json:"operation"`
	Summary   string `json:"summary"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	Kind      string `json:"kind"`
	score     int
}

type SearchResponse struct {
	Results  []SearchResult `json:"results,omitempty"`
	Guidance []string       `json:"guidance,omitempty"`
}

func (c *catalog) search(input SearchInput) SearchResponse {
	query := strings.ToLower(strings.TrimSpace(input.Query))
	if isBroadSearch(input, query) {
		return SearchResponse{Guidance: c.categoryGuidance()}
	}
	terms := strings.Fields(query)
	results := make([]SearchResult, 0)
	for i := range c.operations {
		op := c.operations[i]
		if !matchesFilter(op, input) {
			continue
		}
		score := searchScore(op, query, terms)
		if score == 0 && query != "" {
			continue
		}
		results = append(results, SearchResult{
			Operation: op.ID, Summary: op.Summary, Method: op.Method, Path: op.Path,
			Kind: operationKind(op), score: score,
		})
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].score != results[j].score {
			return results[i].score > results[j].score
		}
		return results[i].Operation < results[j].Operation
	})
	limit := input.Limit
	if limit <= 0 {
		limit = defaultSearchLimit
	}
	limit = min(limit, maximumSearchLimit)
	return SearchResponse{Results: results[:min(len(results), limit)]}
}

func isBroadSearch(input SearchInput, query string) bool {
	return input.Entity == "" && input.Action == "" &&
		(query == "" || slices.Contains([]string{"*", "all", "operation", "operations"}, query))
}

func matchesFilter(op operation, input SearchInput) bool {
	return (input.Entity == "" || strings.EqualFold(op.Entity, input.Entity)) &&
		(input.Action == "" || strings.EqualFold(op.Action, input.Action))
}

func searchScore(op operation, query string, terms []string) int {
	if query == "" {
		return 1
	}
	id := strings.ToLower(op.ID)
	haystack := strings.ToLower(strings.Join([]string{
		op.ID, op.Summary, op.Method, op.Path, op.Entity, op.Action, strings.Join(op.Keywords, " "),
	}, " "))
	score := 0
	if id == query {
		score += 1000
	} else if strings.HasPrefix(id, query) {
		score += 300
	}
	for _, term := range terms {
		if !strings.Contains(haystack, term) {
			return 0
		}
		score += 20
		if strings.Contains(id, term) {
			score += 30
		}
		if strings.Contains(strings.ToLower(op.Summary), term) {
			score += 10
		}
	}
	return score
}

func (c *catalog) categoryGuidance() []string {
	entities := make([]string, 0)
	seen := make(map[string]bool)
	for i := range c.operations {
		op := c.operations[i]
		if !seen[op.Entity] {
			seen[op.Entity] = true
			entities = append(entities, op.Entity)
		}
	}
	slices.Sort(entities)
	return []string{
		"Provide search terms, or entity and action filters; empty searches do not return the whole catalog.",
		"Available entities: " + strings.Join(entities, ", "),
	}
}

func operationKind(op operation) string {
	if op.Method == "GET" {
		return "read"
	}
	return "write"
}
