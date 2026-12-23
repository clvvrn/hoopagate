package examples

import (
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"hoopagate/internal/domain"
	"hoopagate/internal/engine"
	"hoopagate/internal/jsonx"
)

const titlesFile = "titles.json"

type Example struct {
	Name  string `json:"name"`
	Title string `json:"title"`
	Query any    `json:"query"`
}

type Set map[string][]Example

func Load(dir string, registry *domain.Registry, e *engine.Engine) Set {
	set := Set{}

	for _, d := range registry.All() {
		set[d.Graph] = loadGraph(filepath.Join(dir, d.Graph), d.Graph, e)
	}

	return set
}

func loadGraph(dir, graph string, e *engine.Engine) []Example {
	list := []Example{}

	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return list
	}

	sort.Strings(paths)

	titles := readTitles(filepath.Join(dir, titlesFile))

	for _, path := range paths {
		name := filepath.Base(path)
		if name == titlesFile {
			continue
		}

		raw, err := readQuery(path, graph, e)
		if err != nil {
			slog.Warn("пример пропущен", "graph", graph, "file", name, "error", err)
			continue
		}

		title := titles[name]
		if title == "" {
			title = strings.TrimSuffix(name, ".json")
		}

		list = append(list, Example{Name: name, Title: title, Query: raw})
	}

	return list
}

func readQuery(path, graph string, e *engine.Engine) (any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	raw, err := jsonx.Decode(data)
	if err != nil {
		return nil, err
	}

	if _, err := e.Translate(graph, raw); err != nil {
		return nil, err
	}

	return raw, nil
}

func readTitles(path string) map[string]string {
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			slog.Warn("названия примеров не прочитаны", "file", path, "error", err)
		}

		return nil
	}

	var titles map[string]string

	if err := json.Unmarshal(data, &titles); err != nil {
		slog.Warn("названия примеров не разобраны", "file", path, "error", err)

		return nil
	}

	return titles
}
