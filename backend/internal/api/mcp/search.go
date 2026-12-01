package mcp

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

const (
	defaultSearchLimit = 10
	maximumSearchLimit = 20
)

var searchAliases = strings.NewReplacer(
	" block templates ", " blocktemplates ", " block template ", " blocktemplates ",
	" provider types ", " providertypes ", " provider type ", " providertypes ",
	" data sources ", " datasources ", " data source ", " datasources ",
	" saved filters ", " savedfilters ", " saved filter ", " savedfilters ",
	" audit entries ", " auditentries ", " audit entry ", " auditentries ",
	" data files ", " files ", " data file ", " files ",
	" infrastructures ", " infras ", " infrastructure ", " infras ",
	" auditentry ", " auditentries ",
)

type SearchInput struct {
	Query  string `json:"query,omitempty" jsonschema:"natural-language terms, operation ID, route, or keywords"`
	Entity string `json:"entity,omitempty" jsonschema:"entity filter, for example scopes or blocks"`
	Action string `json:"action,omitempty" jsonschema:"action filter, for example list, get, create, or calcdiff"`
	Limit  int    `json:"limit,omitempty" jsonschema:"maximum number of results, at most 20 (default 10)"`
}

type SearchResult struct {
	Operation string `json:"operation"`
	Summary   string `json:"summary"`
	Method    string `json:"method"`
	Path      string `json:"path"`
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
	query = strings.TrimPrefix(query, "/api/")
	terms := searchTerms(query)
	entity := strings.Join(searchTerms(input.Entity), "")
	action := strings.Join(tokenize(input.Action), "_")
	actionEntity, actions := c.entityActions(terms)
	results := make([]SearchResult, 0)
	for i := range c.operations {
		op := c.operations[i]
		if !matchesFilter(op, entity, action) {
			continue
		}
		matchedTerms := terms
		if actionEntity != "" {
			if op.Entity != actionEntity || !slices.Contains(actions, op.Action) {
				continue
			}
			matchedTerms = []string{op.Entity, op.Action}
		}
		score := searchScore(op, query, matchedTerms)
		if score == 0 && query != "" {
			continue
		}
		results = append(results, SearchResult{
			Operation: op.ID, Summary: op.Summary, Method: op.Method, Path: op.Path,
			score: score,
		})
	}
	slices.SortFunc(results, func(a, b SearchResult) int {
		return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.Operation, b.Operation))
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

func matchesFilter(op operation, entity, action string) bool {
	return (entity == "" || op.Entity == entity || strings.TrimSuffix(op.Entity, "s") == entity) &&
		(action == "" || op.Action == action)
}

func tokenize(value string) []string {
	return strings.FieldsFunc(strings.ToLower(value), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

func searchTerms(value string) []string {
	return strings.Fields(searchAliases.Replace(" " + strings.Join(tokenize(value), " ") + " "))
}

// A query consisting of an entity and several operation actions requests any of those actions.
func (c *catalog) entityActions(terms []string) (string, []string) {
	if len(terms) < 3 {
		return "", nil
	}
	var entity string
	var actions []string
	for _, term := range terms {
		switch {
		case slices.ContainsFunc(c.operations, func(op operation) bool { return op.Action == term }):
			actions = append(actions, term)
		case entity == "":
			entity = term
		default:
			return "", nil
		}
	}
	for i := range c.operations {
		op := &c.operations[i]
		if len(actions) >= 2 && (op.Entity == entity || strings.TrimSuffix(op.Entity, "s") == entity) {
			return op.Entity, actions
		}
	}
	return "", nil
}

func searchScore(op operation, query string, terms []string) int {
	id := op.ID
	haystack := strings.ToLower(strings.Join([]string{
		op.ID, op.Summary, op.Method, op.Path, op.Entity, op.Action, strings.Join(op.Keywords, " "),
	}, " "))
	score := 0
	if id == query || strings.TrimPrefix(op.Path, "/") == strings.TrimPrefix(query, "/") {
		score += 1000
	} else if query == "" {
		return 1
	} else if strings.HasPrefix(id, query) {
		score += 300
	}
	if len(terms) == 1 && (op.Entity == terms[0] || strings.TrimSuffix(op.Entity, "s") == terms[0]) {
		score += 100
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
