package age

import (
	"regexp"

	"hoopagate/internal/jsonx"
)

var annotation = regexp.MustCompile(`"(?:[^"\\]|\\.)*"|::(?:vertex|edge|path)`)

func parse(text string) (any, error) {
	cleaned := annotation.ReplaceAllStringFunc(text, func(match string) string {
		if match[0] == '"' {
			return match
		}

		return ""
	})

	return jsonx.Decode([]byte(cleaned))
}
