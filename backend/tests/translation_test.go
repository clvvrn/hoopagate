package tests

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"hoopagate/internal/domain"
	"hoopagate/internal/engine"
	"hoopagate/internal/jsonx"
)

func TestTranslation(t *testing.T) {
	registry, err := domain.LoadDir(filepath.Join("..", "domains"))
	require.NoError(t, err)

	e := engine.New(registry, nil, engine.Options{MaxRows: 1000})

	for _, s := range scenarios {
		t.Run(s.name(), func(t *testing.T) {
			translation, err := e.Translate(s.graph, decodeQuery(t, s))
			require.NoError(t, err)

			assert.Equal(t, s.cypher, translation.Statement.Text)

			params, err := jsonx.Marshal(translation.Statement.Params)
			require.NoError(t, err)

			assert.JSONEq(t, s.params, string(params))

			t.Logf("запрос:   examples/%s/%s", s.graph, s.file)
			t.Logf("Cypher:\n%s", translation.Statement.Text)
			t.Logf("параметры: %s", params)
		})
	}
}
