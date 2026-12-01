package mcp

import (
	"cmp"
	"net/http"
	"slices"
	"strconv"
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
	" datafiles ", " files ", " datafile ", " files ",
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
	method, query := searchMethod(strings.ToLower(strings.TrimSpace(input.Query)))
	query = strings.TrimPrefix(query, "/api/")
	rawEntity, rawAction := strings.TrimSpace(input.Entity), strings.TrimSpace(input.Action)
	entity := strings.Join(searchTerms(rawEntity), "")
	action := strings.Join(tokenize(rawAction), "_")
	if (rawEntity != "" && entity == "") || (rawAction != "" && action == "") {
		return SearchResponse{}
	}
	if isBroadSearch(query, entity, action) {
		return SearchResponse{Guidance: c.categoryGuidance()}
	}
	terms := searchTerms(query)
	actionEntity, actions := c.entityActions(terms)
	results := make([]SearchResult, 0)
	for i := range c.operations {
		op := c.operations[i]
		if !matchesFilter(op, entity, action) || (method != "" && op.Method != method) {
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

func isBroadSearch(query, entity, action string) bool {
	return entity == "" && action == "" &&
		(query == "" || slices.Contains([]string{"*", "all", "operation", "operations"}, query))
}

func matchesFilter(op operation, entity, action string) bool {
	return (entity == "" || matchesEntity(op.Entity, entity)) &&
		(action == "" || op.Action == action)
}

func matchesEntity(entity, term string) bool {
	return entity == term || strings.TrimSuffix(entity, "s") == term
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
	for i, term := range terms {
		index := slices.IndexFunc(c.operations, func(op operation) bool { return matchesEntity(op.Entity, term) })
		if index < 0 {
			continue
		}
		before, ok := c.searchActions(terms[:i])
		if !ok {
			continue
		}
		after, ok := c.searchActions(terms[i+1:])
		if ok && len(before)+len(after) >= 2 {
			return c.operations[index].Entity, append(before, after...)
		}
	}
	return "", nil
}

func (c *catalog) searchActions(terms []string) ([]string, bool) {
	var actions []string
	for len(terms) > 0 {
		if terms[0] == "and" || terms[0] == "or" {
			terms = terms[1:]
			continue
		}
		var action string
		width := 0
		for i := range c.operations {
			name := c.operations[i].Action
			n := strings.Count(name, "_") + 1
			if n > width && n <= len(terms) && strings.Join(terms[:n], "_") == name {
				action, width = name, n
			}
		}
		if width == 0 {
			return nil, false
		}
		actions = append(actions, action)
		terms = terms[width:]
	}
	return actions, true
}

func searchMethod(query string) (string, string) {
	parts := strings.Fields(query)
	if len(parts) == 2 && strings.HasPrefix(parts[1], "/") {
		switch method := strings.ToUpper(parts[0]); method {
		case http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete:
			return method, parts[1]
		}
	}
	return "", query
}

func matchesSearchRoute(path, query string) bool {
	path, query = strings.TrimPrefix(path, "/"), strings.TrimPrefix(query, "/")
	if path == query {
		return true
	}
	prefix, suffix, hasID := strings.Cut(path, "{id}")
	if !hasID {
		return false
	}
	rawID, ok := strings.CutPrefix(query, prefix)
	if !ok {
		return false
	}
	rawID, ok = strings.CutSuffix(rawID, suffix)
	if !ok {
		return false
	}
	id, err := strconv.ParseInt(rawID, 10, 64)
	return err == nil && id > 0
}

func searchScore(op operation, query string, terms []string) int {
	id := op.ID
	if id == query {
		return 1000
	}
	if query == "" {
		return 1
	}
	haystack := strings.ToLower(strings.Join([]string{
		op.ID, op.Summary, op.Method, op.Path, op.Entity, op.Action, strings.Join(op.Keywords, " "),
	}, " "))
	score := 0
	if matchesSearchRoute(op.Path, query) {
		score += 1000
		terms = searchTerms(op.Path)
	} else if strings.HasPrefix(id, query) {
		score += 300
	}
	if len(terms) == 1 && matchesEntity(op.Entity, terms[0]) {
		score += 100
		if op.Action == "list" {
			score += 20
		}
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
