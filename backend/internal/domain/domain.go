package domain

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

type Type string

const (
	String   Type = "string"
	Number   Type = "number"
	Bool     Type = "bool"
	Datetime Type = "datetime"
)

var operators = map[Type][]string{
	String:   {"eq", "ne", "in"},
	Bool:     {"eq", "ne"},
	Number:   {"eq", "ne", "gt", "gte", "lt", "lte", "in"},
	Datetime: {"eq", "ne", "gt", "gte", "lt", "lte", "in"},
}

func Allows(t Type, operator string) bool {
	return slices.Contains(operators[t], operator)
}

type Vertex struct {
	ID         string            `json:"id"`
	Title      string            `json:"title,omitempty"`
	Titles     map[string]string `json:"titles,omitempty"`
	Pos        []int             `json:"pos,omitempty"`
	Properties map[string]Type   `json:"properties"`
}

type Edge struct {
	Title      string          `json:"title,omitempty"`
	Outgoing   string          `json:"outgoing,omitempty"`
	Incoming   string          `json:"incoming,omitempty"`
	Properties map[string]Type `json:"properties"`
	Connects   [][2]string     `json:"connects"`
}

type Schema struct {
	Graph       string            `json:"graph"`
	Description string            `json:"description"`
	MaxHops     int               `json:"max_hops"`
	Vertices    map[string]Vertex `json:"vertices"`
	Edges       map[string]Edge   `json:"edges"`
	Operators   map[Type][]string `json:"operators"`
	OrderBy     []string          `json:"order_by"`
}

type Domain struct {
	Graph       string
	Description string
	MaxHops     int
	vertices    map[string]Vertex
	edges       map[string]Edge
}

func (d *Domain) HasVertex(label string) bool {
	_, ok := d.vertices[label]

	return ok
}

func (d *Domain) HasEdge(label string) bool {
	_, ok := d.edges[label]

	return ok
}

func (d *Domain) IDKey(label string) string {
	return d.vertices[label].ID
}

func (d *Domain) Property(label, name string) (Type, bool) {
	t, ok := d.vertices[label].Properties[name]

	return t, ok
}

func (d *Domain) EdgeProperty(edge, name string) (Type, bool) {
	t, ok := d.edges[edge].Properties[name]

	return t, ok
}

func (d *Domain) Depths(edge, from, to string, outgoing bool, min, max int) (lo, hi int, ok bool) {
	connects := d.edges[edge].Connects
	frontier := map[string]bool{from: true}

	for depth := 1; depth <= max && len(frontier) > 0; depth++ {
		next := map[string]bool{}

		for _, pair := range connects {
			head, tail := pair[0], pair[1]
			if !outgoing {
				head, tail = tail, head
			}

			if frontier[head] {
				next[tail] = true
			}
		}

		if depth >= min && next[to] {
			if !ok {
				lo = depth
			}

			hi, ok = depth, true
		}

		frontier = next
	}

	return lo, hi, ok
}

func (d *Domain) Labels() []string {
	labels := make([]string, 0, len(d.vertices))
	for label := range d.vertices {
		labels = append(labels, label)
	}

	sort.Strings(labels)

	return labels
}

func (d *Domain) EdgeLabels() []string {
	labels := make([]string, 0, len(d.edges))
	for label := range d.edges {
		labels = append(labels, label)
	}

	sort.Strings(labels)

	return labels
}

func (d *Domain) Schema() Schema {
	return Schema{
		Graph:       d.Graph,
		Description: d.Description,
		MaxHops:     d.MaxHops,
		Vertices:    d.vertices,
		Edges:       d.edges,
		Operators:   operators,
		OrderBy:     []string{"target.<свойство>", "steps[N].target.<свойство>", "path.length"},
	}
}

func (d *Domain) Verify(vertices, edges []string) error {
	missingVertices := missing(d.Labels(), vertices)
	missingEdges := missing(d.EdgeLabels(), edges)

	if len(missingVertices) == 0 && len(missingEdges) == 0 {
		return nil
	}

	return fmt.Errorf("граф %q: в базе нет вершин %v и рёбер %v из описания", d.Graph, missingVertices, missingEdges)
}

func (d *Domain) VerifyConnections(edge string, found [][2]string) error {
	var undescribed []string

	for _, pair := range found {
		if !slices.Contains(d.edges[edge].Connects, pair) {
			undescribed = append(undescribed, pair[0]+"->"+pair[1])
		}
	}

	if len(undescribed) == 0 {
		return nil
	}

	sort.Strings(undescribed)

	return fmt.Errorf("граф %q: ребро %s связывает в базе %s, а в connects этого нет", d.Graph, edge, strings.Join(undescribed, ", "))
}

func missing(want, have []string) []string {
	var absent []string

	for _, label := range want {
		if !slices.Contains(have, label) {
			absent = append(absent, label)
		}
	}

	return absent
}
