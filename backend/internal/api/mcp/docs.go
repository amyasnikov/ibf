package mcp

import (
	"embed"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/amyasnikov/infrabuf/internal/api/rest"
)

//go:embed guides/*.md
var guideFiles embed.FS

type guide struct {
	Topic string
	URI   string
	Text  string
}

type guides map[string]guide

type DocsInput struct {
	Topic string `json:"topic,omitempty" jsonschema:"guide topic to read; omit to list topics"`
}

type DocTopic struct {
	Topic string `json:"topic"`
	URI   string `json:"uri"`
}

func loadGuides() (guides, error) {
	entries, err := fs.ReadDir(guideFiles, "guides")
	if err != nil {
		return nil, err
	}
	loaded := make(guides, len(entries))
	for _, entry := range entries {
		data, err := guideFiles.ReadFile("guides/" + entry.Name())
		if err != nil {
			return nil, err
		}
		topic := strings.TrimSuffix(entry.Name(), ".md")
		loaded[topic] = guide{Topic: topic, URI: "infrabuf://docs/" + topic, Text: string(data)}
	}
	return loaded, nil
}

func (g guides) topics() []string {
	return slices.Sorted(maps.Keys(g))
}

func (g guides) read(input DocsInput) (any, error) {
	if input.Topic == "" {
		topics := make([]DocTopic, 0, len(g))
		for _, topic := range g.topics() {
			topics = append(topics, DocTopic{Topic: topic, URI: g[topic].URI})
		}
		return map[string]any{"topics": topics}, nil
	}
	guide, ok := g[input.Topic]
	if !ok {
		return nil, requestError{kind: rest.ErrorKindNotFound, detail: "unknown documentation topic"}
	}
	return map[string]any{"topic": guide.Topic, "uri": guide.URI, "content": guide.Text}, nil
}
