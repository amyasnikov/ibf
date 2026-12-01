package mcp

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSearchNaturalOperationNames(t *testing.T) {
	catalog := testCatalog(t)
	for _, test := range []struct {
		query string
		first string
	}{
		{"block templates list", "blocktemplates.list"},
		{"list block template", "blocktemplates.list"},
		{"data sources", "datasources.list"},
		{"datasources", "datasources.list"},
		{"teams.list_members", "teams.list_members"},
	} {
		t.Run(test.query, func(t *testing.T) {
			results := catalog.search(SearchInput{Query: test.query}).Results
			require.NotEmpty(t, results)
			if test.first == "datasources.list" {
				require.True(t, strings.HasPrefix(results[0].Operation, "datasources."))
				return
			}
			require.Equal(t, test.first, results[0].Operation)
		})
	}
	results := catalog.search(SearchInput{Query: "scopes list create"}).Results
	require.Len(t, results, 2)
	require.ElementsMatch(
		t,
		[]string{"scopes.list", "scopes.create"},
		[]string{results[0].Operation, results[1].Operation},
	)
	results = catalog.search(SearchInput{Entity: "Block Template", Action: "list"}).Results
	require.Len(t, results, 1)
	require.Equal(t, "blocktemplates.list", results[0].Operation)
	results = catalog.search(SearchInput{Query: "/api/infras/{id}/blocktemplates", Action: "list"}).Results
	require.NotEmpty(t, results)
	require.Equal(t, "blocktemplates.list", results[0].Operation)
}

func TestSearchRanksAndBoundsResults(t *testing.T) {
	catalog := testCatalog(t)

	response := catalog.search(SearchInput{Query: "scopes.calcdiff", Limit: 100})
	require.Len(t, response.Results, 1)
	require.Equal(t, "scopes.calcdiff", response.Results[0].Operation)

	response = catalog.search(SearchInput{Action: "get", Limit: 3})
	require.Len(t, response.Results, 3)
	require.True(t, response.Results[0].Operation < response.Results[1].Operation)

	response = catalog.search(SearchInput{})
	require.Empty(t, response.Results)
	require.Len(t, response.Guidance, 2)

	response = catalog.search(SearchInput{Query: "reviewed plan"})
	require.NotEmpty(t, response.Results)
	require.Equal(t, "scopes.applyplanned", response.Results[0].Operation)
}

func TestDescribeResolvesSchemasAndAddsNotes(t *testing.T) {
	catalog := testCatalog(t)

	description, err := catalog.describe("scopes.calcdiff")
	require.NoError(t, err)
	require.Equal(t, "Schedule scope diff", description.Purpose)
	require.Len(t, description.PathParameters, 1)
	require.NotEmpty(t, description.Notes)
	require.NotNil(t, description.Body)

	description, err = catalog.describe("scopes.applyplanned")
	require.NoError(t, err)
	require.Contains(t, description.Notes[1], "user explicitly approves")

	description, err = catalog.describe("blocks.create")
	require.NoError(t, err)
	require.NotContains(t, description.Body, "$ref")

	for _, operation := range []string{"blocktemplates.create", "blocktemplates.update"} {
		description, err = catalog.describe(operation)
		require.NoError(t, err)
		require.Contains(t, description.Documentation, "ibf://docs/form-fields")
		require.Contains(t, description.Documentation, "ibf://docs/validation-api-client")
		var example string
		for _, note := range description.Notes {
			if body, ok := strings.CutPrefix(note, "For example, send "); ok {
				example = body
			}
		}
		require.True(t, json.Valid([]byte(example)))
		for _, key := range []string{"item_schema", "block_accessor", "provider_type", "user_context"} {
			require.Contains(t, example, key)
		}
	}

	_, err = catalog.describe("apitokens.list")
	require.Error(t, err)
}

func TestDocumentationLookup(t *testing.T) {
	guides, err := loadGuides()
	require.NoError(t, err)
	require.ElementsMatch(t, []string{
		"api",
		"block-dependencies",
		"block-validation",
		"consume",
		"deduplicators",
		"form-fields",
		"multiple-providers",
		"naming",
		"overview",
		"permissions",
		"provide",
		"validation-api-client",
	}, guides.topics())

	result, err := guides.read(DocsInput{})
	require.NoError(t, err)
	topics := result.(map[string]any)["topics"].([]DocTopic)
	require.Equal(t, "api", topics[0].Topic)

	result, err = guides.read(DocsInput{Topic: "consume"})
	require.NoError(t, err)
	require.Contains(t, result.(map[string]any)["content"], "scopes.applyplanned")

	linkPattern := regexp.MustCompile(`ibf://docs/[a-z-]+`)
	for _, guide := range guides {
		for _, link := range linkPattern.FindAllString(guide.Text, -1) {
			require.Contains(t, guides, strings.TrimPrefix(link, "ibf://docs/"))
		}
	}
	for _, op := range testCatalog(t).operations {
		for _, link := range documentationLinks(op) {
			require.Contains(t, guides, strings.TrimPrefix(link, "ibf://docs/"))
		}
	}

	_, err = guides.read(DocsInput{Topic: "internal"})
	require.Error(t, err)
}
