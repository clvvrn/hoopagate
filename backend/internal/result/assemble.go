package result

import (
	"errors"
	"fmt"
	"sort"

	"hoopagate/internal/domain"
	"hoopagate/internal/jsonx"
	"hoopagate/internal/query"
)

type Row map[string]any

func Assemble(q *query.Query, d *domain.Domain, rows []Row) ([]*jsonx.Map, error) {
	results := make([]*jsonx.Map, len(rows))

	for i, row := range rows {
		result, err := assembleRow(q, d, row)
		if err != nil {
			return nil, err
		}

		results[i] = result
	}

	return results, nil
}

func assembleRow(q *query.Query, d *domain.Domain, row Row) (*jsonx.Map, error) {
	result := jsonx.NewMap()
	steps := map[int]*jsonx.Map{}

	put := func(step int, key string, value any) {
		if q.Flat {
			result.Set(key, value)
			return
		}

		if steps[step] == nil {
			steps[step] = jsonx.NewMap()
			steps[step].Set("step", step)
		}

		steps[step].Set(key, value)
	}

	for _, item := range q.Returns {
		switch item.Kind {
		case query.ReturnPath:
			entries, err := pathEntries(d, row, len(q.Steps))
			if err != nil {
				return nil, err
			}

			result.Set("path", entries)
		case query.ReturnTarget:
			target := jsonx.NewMap()
			target.Set("label", q.Steps[item.Step].Target.Label)
			target.Set("properties", row[item.Column])
			put(item.Step, "target", target)
		default:
			properties, err := edgeProperties(row[item.Column])
			if err != nil {
				return nil, err
			}

			edge := jsonx.NewMap()
			edge.Set("properties", properties)
			put(item.Step, "edge", edge)
		}
	}

	if len(steps) > 0 {
		indexes := make([]int, 0, len(steps))
		for index := range steps {
			indexes = append(indexes, index)
		}

		sort.Ints(indexes)

		list := make([]any, len(indexes))
		for i, index := range indexes {
			list[i] = steps[index]
		}

		result.Set("steps", list)
	}

	return result, nil
}

func edgeProperties(value any) (any, error) {
	list, ok := value.([]any)
	if !ok {
		return value, nil
	}

	properties := make([]any, len(list))

	for i, item := range list {
		edge, ok := item.(*jsonx.Map)
		if !ok {
			return nil, errors.New("ребро: ожидается объект")
		}

		properties[i], _ = edge.Get("properties")
	}

	return properties, nil
}

func pathEntries(d *domain.Domain, row Row, steps int) ([]any, error) {
	var nodes, edges []any

	for k := range steps {
		partNodes, nodesOK := row[fmt.Sprintf("path_nodes_%d", k)].([]any)
		partEdges, edgesOK := row[fmt.Sprintf("path_edges_%d", k)].([]any)

		if !nodesOK || !edgesOK || len(partNodes) != len(partEdges)+1 {
			return nil, errors.New("путь: вершины и рёбра не согласованы")
		}

		if k > 0 {
			partNodes = partNodes[1:]
		}

		nodes = append(nodes, partNodes...)
		edges = append(edges, partEdges...)
	}

	path := make([]any, len(nodes))

	for i, item := range nodes {
		node, ok := item.(*jsonx.Map)
		if !ok {
			return nil, errors.New("путь: вершина не объект")
		}

		label, _ := node.Get("label")
		name, _ := label.(string)
		id, _ := node.Get("id")
		properties, _ := node.Get("properties")

		if props, ok := properties.(*jsonx.Map); ok {
			if key, found := props.Get(d.IDKey(name)); found {
				id = key
			}
		}

		var next any

		if i < len(edges) {
			edge, ok := edges[i].(*jsonx.Map)
			if !ok {
				return nil, errors.New("путь: ребро не объект")
			}

			next, _ = edge.Get("label")
		}

		entry := jsonx.NewMap()
		entry.Set("label", label)
		entry.Set("id", id)
		entry.Set("edge_to_next", next)
		path[i] = entry
	}

	return path, nil
}
