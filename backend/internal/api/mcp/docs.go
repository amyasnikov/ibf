package mcp

import (
	"embed"
	"io/fs"
	"sort"
	"strings"
)

//go:embed guides/*.md
var guideFiles embed.FS

type guide struct {
	Topic string
	URI   string
	Text  string
}

type DocsInput struct {
	Topic string `json:"topic,omitempty"`
}

type DocTopic struct {
	Topic string `json:"topic"`
	URI   string `json:"uri"`
}

func loadGuides() (map[string]guide, error) {
	entries, err := fs.ReadDir(guideFiles, "guides")
	if err != nil {
		return nil, err
	}
	guides := make(map[string]guide, len(entries))
	for _, entry := range entries {
		data, err := guideFiles.ReadFile("guides/" + entry.Name())
		if err != nil {
			return nil, err
		}
		topic := strings.TrimSuffix(entry.Name(), ".md")
		guides[topic] = guide{Topic: topic, URI: "infrabuf://docs/" + topic, Text: string(data)}
	}
	return guides, nil
}

func readDocs(guides map[string]guide, input DocsInput) (any, error) {
	if input.Topic == "" {
		topics := make([]DocTopic, 0, len(guides))
		for _, guide := range guides {
			topics = append(topics, DocTopic{Topic: guide.Topic, URI: guide.URI})
		}
		sort.Slice(topics, func(i, j int) bool { return topics[i].Topic < topics[j].Topic })
		return map[string]any{"topics": topics}, nil
	}
	guide, ok := guides[input.Topic]
	if !ok {
		return nil, requestError("unknown documentation topic")
	}
	return map[string]any{"topic": guide.Topic, "uri": guide.URI, "content": guide.Text}, nil
}
