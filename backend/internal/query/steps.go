package query

import (
	"encoding/json"
	"fmt"
	"strconv"

	"hoopagate/internal/domain"
)

func parseSteps(raw any, d *domain.Domain, start string) ([]Step, error) {
	list, _ := raw.([]any)
	if len(list) == 0 {
		return nil, invalid("steps: ожидается непустой массив")
	}

	steps := make([]Step, len(list))

	for i, item := range list {
		where := fmt.Sprintf("steps[%d]", i)

		body, err := mapping(item, where, "follow", "target")
		if err != nil {
			return nil, err
		}

		followRaw, _ := body.Get("follow")
		targetRaw, _ := body.Get("target")

		if steps[i], err = parseStep(followRaw, targetRaw, where, d, start); err != nil {
			return nil, err
		}

		start = steps[i].Target.Label
	}

	return steps, nil
}

func parseStep(followRaw, targetRaw any, where string, d *domain.Domain, from string) (Step, error) {
	follow, err := parseFollow(followRaw, where+".follow", d)
	if err != nil {
		return Step{}, err
	}

	target, err := parseNode(targetRaw, where+".target", d)
	if err != nil {
		return Step{}, err
	}

	lo, hi, ok := d.Depths(follow.Edge, from, target.Label, follow.Direction == Outgoing, follow.MinHops, follow.MaxHops)
	if !ok {
		depth := strconv.Itoa(follow.MinHops)
		if follow.MaxHops != follow.MinHops {
			depth += ".." + strconv.Itoa(follow.MaxHops)
		}

		return Step{}, invalid("%s.follow: %s (%s) не ведёт из %s в %s при глубине %s", where, follow.Edge, follow.Direction, from, target.Label, depth)
	}

	follow.MinDepth, follow.MaxDepth = lo, hi

	return Step{follow, target}, nil
}

func parseFollow(raw any, where string, d *domain.Domain) (Follow, error) {
	body, err := mapping(raw, where, "edge", "direction", "min_hops", "max_hops", "where")
	if err != nil {
		return Follow{}, err
	}

	edgeRaw, _ := body.Get("edge")

	edge, _ := edgeRaw.(string)
	if !d.HasEdge(edge) {
		return Follow{}, invalid("%s.edge: ребро %v не входит в белый список", where, edgeRaw)
	}

	directionRaw, _ := body.Get("direction")

	direction := Direction(fmt.Sprint(directionRaw))
	if direction != Incoming && direction != Outgoing {
		return Follow{}, invalid("%s.direction: допустимы incoming, outgoing", where)
	}

	maxRaw, ok := body.Get("max_hops")
	if !ok {
		return Follow{}, invalid("%s.max_hops: поле обязательно", where)
	}

	minRaw, ok := body.Get("min_hops")
	if !ok {
		minRaw = json.Number("1")
	}

	minHops, minOK := integer(minRaw)

	maxHops, maxOK := integer(maxRaw)
	if !minOK || !maxOK {
		return Follow{}, invalid("%s: глубина должна быть целым числом", where)
	}

	if minHops < 1 || minHops > maxHops || maxHops > d.MaxHops {
		return Follow{}, invalid("%s: нужно 1 <= min_hops <= max_hops <= %d", where, d.MaxHops)
	}

	follow := Follow{Edge: edge, Direction: direction, MinHops: minHops, MaxHops: maxHops}

	whereRaw, ok := body.Get("where")
	if !ok {
		return follow, nil
	}

	if maxHops != 1 {
		return Follow{}, invalid("%s.where: фильтр по свойствам ребра работает только при max_hops = 1", where)
	}

	follow.Where, err = parseFilter(whereRaw, where+".where", "ребра "+edge, func(name string) (domain.Type, bool) {
		return d.EdgeProperty(edge, name)
	})

	return follow, err
}
