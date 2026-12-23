package query

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"hoopagate/internal/domain"
	"hoopagate/internal/jsonx"
)

var (
	datetimeValue = regexp.MustCompile(`^\d{4}(-\d{2}(-\d{2}(T\d{2}:\d{2}(:\d{2})?)?)?)?$`)
	allOperators  = []string{OpEq, OpNe, OpGt, OpGte, OpLt, OpLte, OpIn}
)

func parseFilter(raw any, where, owner string, typeOf func(string) (domain.Type, bool)) ([]Filter, error) {
	object, ok := raw.(*jsonx.Map)
	if !ok {
		return nil, invalid("%s: ожидается объект", where)
	}

	filters := make([]Filter, 0, object.Len())

	for _, key := range object.Keys() {
		kind, ok := typeOf(key)
		if !ok {
			return nil, invalid("%s: у %s нет свойства %s", where, owner, key)
		}

		path := where + "." + key
		value, _ := object.Get(key)

		conditions, isObject := value.(*jsonx.Map)
		if !isObject {
			filter, err := parseCondition(key, OpEq, value, kind, path)
			if err != nil {
				return nil, err
			}

			filters = append(filters, filter)

			continue
		}

		if conditions.Len() == 0 {
			return nil, invalid("%s: объект с операторами пуст", path)
		}

		for _, op := range conditions.Keys() {
			operand, _ := conditions.Get(op)

			filter, err := parseCondition(key, op, operand, kind, path+"."+op)
			if err != nil {
				return nil, err
			}

			filters = append(filters, filter)
		}
	}

	return filters, nil
}

func parseCondition(key, op string, operand any, kind domain.Type, where string) (Filter, error) {
	if !slices.Contains(allOperators, op) {
		return Filter{}, invalid("%s: неизвестный оператор %q, допустимы %s", where, op, strings.Join(allOperators, ", "))
	}

	if !domain.Allows(kind, op) {
		return Filter{}, invalid("%s: оператор %s не применим к свойству типа %s", where, op, kind)
	}

	if op != OpIn {
		return Filter{key, op, operand}, checkValue(operand, kind, where)
	}

	list, _ := operand.([]any)
	if len(list) == 0 {
		return Filter{}, invalid("%s: in ожидает непустой массив", where)
	}

	for i, item := range list {
		if err := checkValue(item, kind, fmt.Sprintf("%s[%d]", where, i)); err != nil {
			return Filter{}, err
		}
	}

	return Filter{key, op, list}, nil
}

func checkValue(value any, kind domain.Type, where string) error {
	valid := false

	switch kind {
	case domain.String:
		_, valid = value.(string)
	case domain.Number:
		_, valid = value.(json.Number)
	case domain.Bool:
		_, valid = value.(bool)
	case domain.Datetime:
		text, ok := value.(string)
		valid = ok && datetimeValue.MatchString(text)
	}

	if valid {
		return nil
	}

	if kind == domain.Datetime {
		return invalid("%s: ожидается время ISO 8601, например 2026-10-01T13:05", where)
	}

	return invalid("%s: ожидается значение типа %s", where, kind)
}
