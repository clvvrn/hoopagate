package query

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"hoopagate/internal/domain"
	"hoopagate/internal/jsonx"
)

type InvalidError struct {
	Message string
}

func (e *InvalidError) Error() string {
	return e.Message
}

func invalid(format string, args ...any) error {
	return &InvalidError{fmt.Sprintf(format, args...)}
}

func Parse(raw any, d *domain.Domain) (*Query, error) {
	body, err := mapping(raw, "query", "from", "follow", "steps", "target", "return", "order_by", "limit")
	if err != nil {
		return nil, err
	}

	followRaw, flat := body.Get("follow")
	stepsRaw, hasSteps := body.Get("steps")

	if flat == hasSteps {
		return nil, invalid("нужно ровно одно из полей follow и steps")
	}

	if _, extra := body.Get("target"); extra && hasSteps {
		return nil, invalid("target: в составном запросе цель задаётся в steps[N].target")
	}

	fromRaw, _ := body.Get("from")

	start, err := parseNode(fromRaw, "from", d)
	if err != nil {
		return nil, err
	}

	var steps []Step

	if flat {
		targetRaw, _ := body.Get("target")

		var step Step
		if step, err = parseStep(followRaw, targetRaw, "query", d, start.Label); err == nil {
			steps = []Step{step}
		}
	} else {
		steps, err = parseSteps(stepsRaw, d, start.Label)
	}

	if err != nil {
		return nil, err
	}

	returnRaw, _ := body.Get("return")

	returns, err := parseReturns(returnRaw, len(steps), flat)
	if err != nil {
		return nil, err
	}

	orderRaw, hasOrder := body.Get("order_by")

	orderBy, err := parseOrder(orderRaw, hasOrder, steps, flat, d)
	if err != nil {
		return nil, err
	}

	limit, err := parseLimit(body)
	if err != nil {
		return nil, err
	}

	return &Query{Start: start, Steps: steps, Returns: returns, OrderBy: orderBy, Flat: flat, Limit: limit}, nil
}

func parseLimit(body *jsonx.Map) (int, error) {
	raw, ok := body.Get("limit")
	if !ok {
		return 0, nil
	}

	limit, ok := integer(raw)
	if !ok || limit < 1 {
		return 0, invalid("limit: нужно целое число не меньше 1")
	}

	return limit, nil
}

func mapping(raw any, where string, allowed ...string) (*jsonx.Map, error) {
	object, ok := raw.(*jsonx.Map)
	if !ok {
		return nil, invalid("%s: ожидается объект", where)
	}

	var unknown []string

	for _, key := range object.Keys() {
		if !slices.Contains(allowed, key) {
			unknown = append(unknown, "'"+key+"'")
		}
	}

	if len(unknown) > 0 {
		slices.Sort(unknown)

		return nil, invalid("%s: неизвестные поля [%s]", where, strings.Join(unknown, ", "))
	}

	return object, nil
}

func parseNode(raw any, where string, d *domain.Domain) (Node, error) {
	body, err := mapping(raw, where, "label", "where")
	if err != nil {
		return Node{}, err
	}

	labelRaw, _ := body.Get("label")

	label, _ := labelRaw.(string)
	if !d.HasVertex(label) {
		return Node{}, invalid("%s.label: метка %v не входит в белый список", where, labelRaw)
	}

	whereRaw, ok := body.Get("where")
	if !ok {
		return Node{Label: label}, nil
	}

	filters, err := parseFilter(whereRaw, where+".where", "метки "+label, func(name string) (domain.Type, bool) {
		return d.Property(label, name)
	})

	return Node{Label: label, Where: filters}, err
}

func integer(value any) (int, bool) {
	number, ok := value.(json.Number)
	if !ok {
		return 0, false
	}

	parsed, err := strconv.Atoi(number.String())

	return parsed, err == nil
}
