package query

import (
	"fmt"
	"regexp"
	"strconv"
)

var returnItem = regexp.MustCompile(`^(?:steps\[(\d+)\]\.)?(target|edge)\.properties$`)

func parseReturns(raw any, steps int, flat bool) ([]ReturnItem, error) {
	list, _ := raw.([]any)
	if len(list) == 0 {
		return nil, invalid("return: ожидается непустой массив")
	}

	items := make([]ReturnItem, 0, len(list))
	seen := map[string]bool{}

	for _, text := range list {
		item, err := parseReturnItem(text, steps, flat)
		if err != nil {
			return nil, err
		}

		if seen[item.Column] {
			return nil, invalid("return: элементы повторяются")
		}

		seen[item.Column] = true

		items = append(items, item)
	}

	return items, nil
}

func parseReturnItem(raw any, steps int, flat bool) (ReturnItem, error) {
	text, _ := raw.(string)

	if text == string(ReturnPath) {
		return ReturnItem{Kind: ReturnPath, Column: "path"}, nil
	}

	match := returnItem.FindStringSubmatch(text)
	if match == nil {
		return ReturnItem{}, invalid("return: неизвестный элемент %v", raw)
	}

	if flat == (match[1] != "") {
		return ReturnItem{}, invalid("return: %q не подходит к форме запроса", text)
	}

	step, _ := strconv.Atoi(match[1])
	if step >= steps {
		return ReturnItem{}, invalid("return: шага %d нет в запросе", step)
	}

	kind := ReturnKind(match[2])

	column := string(kind)
	if !flat {
		column = fmt.Sprintf("steps_%d_%s", step, kind)
	}

	return ReturnItem{kind, step, column}, nil
}
