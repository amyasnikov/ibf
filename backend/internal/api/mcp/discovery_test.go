package mcp

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/infrabuf/internal/api/rest"
)

func TestSearchRanksAndBoundsResults(t *testing.T) {
	catalog := newCatalog(Services{})

	response := catalog.search(SearchInput{Query: "scopes.calcdiff", Limit: 100})
	require.Len(t, response.Results, 1)
	require.Equal(t, "scopes.calcdiff", response.Results[0].Operation)
	require.Equal(t, "write", response.Results[0].Kind)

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
	catalog := newCatalog(Services{})
	document, err := parseOpenAPI(rest.OpenAPISpec)
	require.NoError(t, err)

	description, err := catalog.describe(document, "scopes.calcdiff")
	require.NoError(t, err)
	require.Equal(t, "Schedule scope diff", description.Purpose)
	require.Len(t, description.PathParameters, 1)
	require.NotEmpty(t, description.Notes)
	require.NotNil(t, description.Body)

	description, err = catalog.describe(document, "scopes.applyplanned")
	require.NoError(t, err)
	require.Contains(t, description.Notes[1], "user explicitly approves")

	description, err = catalog.describe(document, "blocks.create")
	require.NoError(t, err)
	require.NotContains(t, description.Body, "$ref")

	_, err = catalog.describe(document, "apitokens.list")
	require.Error(t, err)
}

func TestDocumentationLookup(t *testing.T) {
	guides, err := loadGuides()
	require.NoError(t, err)
	require.Len(t, guides, 4)

	result, err := readDocs(guides, DocsInput{})
	require.NoError(t, err)
	topics := result.(map[string]any)["topics"].([]DocTopic)
	require.Equal(t, "api", topics[0].Topic)

	result, err = readDocs(guides, DocsInput{Topic: "consume"})
	require.NoError(t, err)
	require.Contains(t, result.(map[string]any)["content"], "scopes.applyplanned")

	_, err = readDocs(guides, DocsInput{Topic: "internal"})
	require.Error(t, err)
}
