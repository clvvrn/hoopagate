package domain

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
)

var (
	graphName  = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)
	identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

type file struct {
	Graph       string `json:"graph"`
	Description string `json:"description"`
	MaxHops     int    `json:"max_hops"`
	Vertices    map[string]struct {
		ID         string            `json:"id"`
		Title      string            `json:"title"`
		Titles     map[string]string `json:"titles"`
		Pos        []int             `json:"pos"`
		Properties map[string]string `json:"properties"`
	} `json:"vertices"`
	Edges map[string]struct {
		Title      string            `json:"title"`
		Outgoing   string            `json:"outgoing"`
		Incoming   string            `json:"incoming"`
		Properties map[string]string `json:"properties"`
		Connects   [][]string        `json:"connects"`
	} `json:"edges"`
}

func Load(path string) (*Domain, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	var f file
	if err := decoder.Decode(&f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	if decoder.More() {
		return nil, fmt.Errorf("%s: после объекта есть лишние данные", path)
	}

	d, err := build(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	return d, nil
}

func LoadDir(dir string) (*Registry, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}

	if len(paths) == 0 {
		return nil, fmt.Errorf("%s: нет файлов *.json с описанием графов", dir)
	}

	sort.Strings(paths)

	registry := &Registry{domains: make(map[string]*Domain, len(paths))}
	sources := make(map[string]string, len(paths))

	for _, path := range paths {
		d, err := Load(path)
		if err != nil {
			return nil, err
		}

		if first, dup := sources[d.Graph]; dup {
			return nil, fmt.Errorf("%s: граф %q уже описан в %s", path, d.Graph, first)
		}

		sources[d.Graph] = path
		registry.domains[d.Graph] = d
	}

	return registry, nil
}

func build(f file) (*Domain, error) {
	if !graphName.MatchString(f.Graph) {
		return nil, fmt.Errorf("graph: недопустимое имя %q", f.Graph)
	}

	if f.MaxHops < 1 {
		return nil, errors.New("max_hops: нужно число не меньше 1")
	}

	if len(f.Vertices) == 0 {
		return nil, errors.New("vertices: нужна хотя бы одна метка")
	}

	if len(f.Edges) == 0 {
		return nil, errors.New("edges: нужна хотя бы одна метка")
	}

	vertices := make(map[string]Vertex, len(f.Vertices))

	for label, vertex := range f.Vertices {
		if !identifier.MatchString(label) {
			return nil, fmt.Errorf("vertices: недопустимая метка %q", label)
		}

		if !identifier.MatchString(vertex.ID) {
			return nil, fmt.Errorf("vertices.%s.id: недопустимое имя свойства %q", label, vertex.ID)
		}

		properties, err := properties(vertex.Properties, "vertices."+label)
		if err != nil {
			return nil, err
		}

		if _, ok := properties[vertex.ID]; !ok {
			return nil, fmt.Errorf("vertices.%s.id: свойство %q не описано в properties", label, vertex.ID)
		}

		if err := checkTitles(vertex.Titles, properties, "vertices."+label); err != nil {
			return nil, err
		}

		vertices[label] = Vertex{ID: vertex.ID, Title: vertex.Title, Titles: vertex.Titles, Pos: vertex.Pos, Properties: properties}
	}

	if err := checkPositions(vertices); err != nil {
		return nil, err
	}

	edges := make(map[string]Edge, len(f.Edges))

	for label, edge := range f.Edges {
		where := "edges." + label

		if !identifier.MatchString(label) {
			return nil, fmt.Errorf("edges: недопустимая метка %q", label)
		}

		properties, err := properties(edge.Properties, where)
		if err != nil {
			return nil, err
		}

		if len(edge.Connects) == 0 {
			return nil, fmt.Errorf("%s.connects: нужна хотя бы одна пара меток", where)
		}

		connects := make([][2]string, 0, len(edge.Connects))

		for _, pair := range edge.Connects {
			if len(pair) != 2 {
				return nil, fmt.Errorf("%s.connects: пара должна состоять из двух меток, получено %v", where, pair)
			}

			for _, end := range pair {
				if _, ok := vertices[end]; !ok {
					return nil, fmt.Errorf("%s.connects: метка %q не описана в vertices", where, end)
				}
			}

			connects = append(connects, [2]string{pair[0], pair[1]})
		}

		sort.Slice(connects, func(i, j int) bool {
			if connects[i][0] != connects[j][0] {
				return connects[i][0] < connects[j][0]
			}

			return connects[i][1] < connects[j][1]
		})

		edges[label] = Edge{edge.Title, edge.Outgoing, edge.Incoming, properties, slices.Compact(connects)}
	}

	return &Domain{f.Graph, f.Description, f.MaxHops, vertices, edges}, nil
}

func properties(raw map[string]string, where string) (map[string]Type, error) {
	result := make(map[string]Type, len(raw))

	for name, text := range raw {
		if !identifier.MatchString(name) {
			return nil, fmt.Errorf("%s.properties: недопустимое имя свойства %q", where, name)
		}

		t := Type(text)
		if _, ok := operators[t]; !ok {
			return nil, fmt.Errorf("%s.properties.%s: неизвестный тип %q, допустимы string, number, bool, datetime", where, name, text)
		}

		result[name] = t
	}

	return result, nil
}

func checkPositions(vertices map[string]Vertex) error {
	placed := make(map[[2]int]string)

	for label, vertex := range vertices {
		if len(vertex.Pos) == 0 {
			continue
		}

		if len(vertex.Pos) != 2 || vertex.Pos[0] < 0 || vertex.Pos[1] < 0 {
			return fmt.Errorf("vertices.%s.pos: нужны два неотрицательных числа [колонка, строка]", label)
		}

		cell := [2]int{vertex.Pos[0], vertex.Pos[1]}

		if other, ok := placed[cell]; ok {
			return fmt.Errorf("vertices.%s.pos: клетка %v уже занята меткой %s", label, vertex.Pos, other)
		}

		placed[cell] = label
	}

	if len(placed) != 0 && len(placed) != len(vertices) {
		return errors.New("vertices.*.pos: положение нужно задать у всех меток или ни у одной")
	}

	return nil
}

func checkTitles(titles map[string]string, described map[string]Type, where string) error {
	for name := range titles {
		if _, ok := described[name]; !ok {
			return fmt.Errorf("%s.titles: свойство %q не описано в properties", where, name)
		}
	}

	return nil
}
