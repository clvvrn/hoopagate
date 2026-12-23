package query

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"

	"hoopagate/internal/domain"
)

var orderField = regexp.MustCompile(`^(?:steps\[(\d+)\]\.)?target\.([A-Za-z_]\w*)$`)

func parseOrder(raw any, present bool, steps []Step, flat bool, d *domain.Domain) ([]Order, error) {
	var orders []Order

	if present {
		list, _ := raw.([]any)
		if len(list) == 0 {
			return nil, invalid("order_by: ожидается непустой массив")
		}

		for i, item := range list {
			order, err := parseOrderItem(item, fmt.Sprintf("order_by[%d]", i), steps, flat, d)
			if err != nil {
				return nil, err
			}

			if slices.ContainsFunc(orders, func(o Order) bool { return sameKey(o, order) }) {
				return nil, invalid("order_by[%d]: поле повторяется", i)
			}

			orders = append(orders, order)
		}
	}

	last := len(steps) - 1
	tiebreak := Order{Kind: OrderTarget, Step: last, Property: d.IDKey(steps[last].Target.Label)}

	if !slices.ContainsFunc(orders, func(o Order) bool { return sameKey(o, tiebreak) }) {
		orders = append(orders, tiebreak)
	}

	return orders, nil
}

func sameKey(a, b Order) bool {
	return a.Kind == b.Kind && a.Step == b.Step && a.Property == b.Property
}

func parseOrderItem(raw any, where string, steps []Step, flat bool, d *domain.Domain) (Order, error) {
	body, err := mapping(raw, where, "field", "direction")
	if err != nil {
		return Order{}, err
	}

	order := Order{}

	if directionRaw, ok := body.Get("direction"); ok {
		switch directionRaw {
		case "asc":
		case "desc":
			order.Desc = true
		default:
			return Order{}, invalid("%s.direction: допустимы asc, desc", where)
		}
	}

	fieldRaw, _ := body.Get("field")
	field, _ := fieldRaw.(string)

	if field == string(OrderPathLength) {
		order.Kind = OrderPathLength

		return order, nil
	}

	match := orderField.FindStringSubmatch(field)
	if match == nil {
		return Order{}, invalid("%s.field: неизвестное поле %v, допустимы target.<свойство>, steps[N].target.<свойство>, path.length", where, fieldRaw)
	}

	if flat == (match[1] != "") {
		return Order{}, invalid("%s.field: %q не подходит к форме запроса", where, field)
	}

	step, _ := strconv.Atoi(match[1])
	if step >= len(steps) {
		return Order{}, invalid("%s.field: шага %d нет в запросе", where, step)
	}

	label := steps[step].Target.Label
	if _, ok := d.Property(label, match[2]); !ok {
		return Order{}, invalid("%s.field: у метки %s нет свойства %s", where, label, match[2])
	}

	order.Kind, order.Step, order.Property = OrderTarget, step, match[2]

	return order, nil
}
