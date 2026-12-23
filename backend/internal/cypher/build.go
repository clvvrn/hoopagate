package cypher

import (
	"fmt"
	"strings"

	"hoopagate/internal/jsonx"
	"hoopagate/internal/query"
)

type Statement struct {
	Text    string
	Params  *jsonx.Map
	Columns []string
}

type column struct {
	name       string
	expression string
}

func Build(q *query.Query) Statement {
	params := jsonx.NewMap()
	plan := planOf(q)

	var clauses []string

	carried := []string{"n0"}

	for k, step := range q.Steps {
		i := k + 1
		last := k == len(q.Steps)-1

		var conditions []string

		start := fmt.Sprintf("(n%d)", k)
		if k == 0 {
			start, conditions = buildNode(q.Start, "n0", params, conditions)
		}

		edge, conditions := buildEdge(step.Follow, i, params, conditions)
		target, conditions := buildNode(step.Target, fmt.Sprintf("n%d", i), params, conditions)

		match := "MATCH "
		if plan.rels[k] {
			match += fmt.Sprintf("p%d = ", i)
		}

		match += start + edge + target
		if len(conditions) > 0 {
			match += "\nWHERE " + strings.Join(conditions, " AND ")
		}

		clauses = append(clauses, match)

		carried = append(carried, fmt.Sprintf("n%d", i))
		items := append([]string{}, carried...)

		if plan.nodes[k] {
			items = append(items, fmt.Sprintf("nodes(p%d) AS pn%d", i, i))
			carried = append(carried, fmt.Sprintf("pn%d", i))
		}

		if plan.rels[k] {
			items = append(items, fmt.Sprintf("relationships(p%d) AS pe%d", i, i))
			carried = append(carried, fmt.Sprintf("pe%d", i))
		}

		if plan.edge[k] {
			items = append(items, fmt.Sprintf("e%d", i))
			carried = append(carried, fmt.Sprintf("e%d", i))
		}

		with := "WITH "

		if last {
			orderBy := make([]string, len(q.OrderBy))

			for j, order := range q.OrderBy {
				expression := "plen"
				if order.Kind == query.OrderTarget {
					expression = fmt.Sprintf("n%d.%s", order.Step+1, order.Property)
				}

				orderBy[j] = expression + direction(order)
			}

			if plan.length {
				lengths := make([]string, len(q.Steps))
				for j := range q.Steps {
					lengths[j] = fmt.Sprintf("size(pe%d)", j+1)
					if j == k {
						lengths[j] = fmt.Sprintf("size(relationships(p%d))", i)
					}
				}

				items = append(items, strings.Join(lengths, " + ")+" AS plen")
			}

			with += strings.Join(items, ", ") + "\nORDER BY " + strings.Join(orderBy, ", ")
			if q.Limit > 0 {
				with += fmt.Sprintf("\nLIMIT %d", q.Limit)
			}
		} else {
			with += strings.Join(items, ", ")
		}

		clauses = append(clauses, with)
	}

	columns := returnColumns(q)
	expressions := make([]string, len(columns))
	names := make([]string, len(columns))

	for i, c := range columns {
		expressions[i] = c.expression + " AS " + c.name
		names[i] = c.name
	}

	clauses = append(clauses, "RETURN "+strings.Join(expressions, ", "))

	return Statement{strings.Join(clauses, "\n"), params, names}
}

func SQL(graph string, st Statement) string {
	body := "  " + strings.ReplaceAll(st.Text, "\n", "\n  ")

	arguments := ""
	if st.Params.Len() > 0 {
		arguments = ", $1"
	}

	return fmt.Sprintf("SELECT * FROM cypher('%s', $$\n%s\n$$%s) AS (%s agtype)", graph, body, arguments, strings.Join(st.Columns, " agtype, "))
}

type needs struct {
	nodes  []bool
	rels   []bool
	edge   []bool
	length bool
}

func planOf(q *query.Query) needs {
	steps := len(q.Steps)
	plan := needs{make([]bool, steps), make([]bool, steps), make([]bool, steps), false}

	path := false

	for _, item := range q.Returns {
		switch {
		case item.Kind == query.ReturnPath:
			path = true
		case item.Kind == query.ReturnEdge && q.Steps[item.Step].Follow.MaxHops == 1:
			plan.edge[item.Step] = true
		case item.Kind == query.ReturnEdge:
			plan.rels[item.Step] = true
		}
	}

	for _, order := range q.OrderBy {
		if order.Kind == query.OrderPathLength {
			plan.length = true
		}
	}

	for k := range q.Steps {
		plan.nodes[k] = path
		plan.rels[k] = plan.rels[k] || path || plan.length
	}

	return plan
}

func direction(order query.Order) string {
	if order.Desc {
		return " DESC"
	}

	return " ASC"
}

var operators = map[string]string{
	query.OpEq:  "=",
	query.OpNe:  "<>",
	query.OpGt:  ">",
	query.OpGte: ">=",
	query.OpLt:  "<",
	query.OpLte: "<=",
	query.OpIn:  "IN",
}

func buildProperties(filters []query.Filter, variable string, params *jsonx.Map, conditions []string) (string, []string) {
	var equalities []string

	for _, filter := range filters {
		name := fmt.Sprintf("p%d", params.Len()+1)
		params.Set(name, filter.Value)

		if filter.Op == query.OpEq {
			equalities = append(equalities, fmt.Sprintf("%s: $%s", filter.Key, name))
			continue
		}

		conditions = append(conditions, fmt.Sprintf("%s.%s %s $%s", variable, filter.Key, operators[filter.Op], name))
	}

	if len(equalities) == 0 {
		return "", conditions
	}

	return " {" + strings.Join(equalities, ", ") + "}", conditions
}

func buildNode(node query.Node, variable string, params *jsonx.Map, conditions []string) (string, []string) {
	properties, conditions := buildProperties(node.Where, variable, params, conditions)

	return fmt.Sprintf("(%s:%s%s)", variable, node.Label, properties), conditions
}

func buildEdge(follow query.Follow, index int, params *jsonx.Map, conditions []string) (string, []string) {
	depth := ""
	if follow.MaxHops != 1 {
		depth = fmt.Sprintf("*%d..%d", follow.MinDepth, follow.MaxDepth)
	}

	variable := fmt.Sprintf("e%d", index)
	properties, conditions := buildProperties(follow.Where, variable, params, conditions)
	edge := fmt.Sprintf("[%s:%s%s%s]", variable, follow.Edge, depth, properties)

	if follow.Direction == query.Outgoing {
		return "-" + edge + "->", conditions
	}

	return "<-" + edge + "-", conditions
}

func returnColumns(q *query.Query) []column {
	var columns []column

	for _, item := range q.Returns {
		switch item.Kind {
		case query.ReturnPath:
			for k := range q.Steps {
				columns = append(columns,
					column{fmt.Sprintf("path_nodes_%d", k), fmt.Sprintf("pn%d", k+1)},
					column{fmt.Sprintf("path_edges_%d", k), fmt.Sprintf("pe%d", k+1)})
			}
		case query.ReturnTarget:
			columns = append(columns, column{item.Column, fmt.Sprintf("properties(n%d)", item.Step+1)})
		default:
			expression := fmt.Sprintf("pe%d", item.Step+1)
			if q.Steps[item.Step].Follow.MaxHops == 1 {
				expression = fmt.Sprintf("properties(e%d)", item.Step+1)
			}

			columns = append(columns, column{item.Column, expression})
		}
	}

	return columns
}
