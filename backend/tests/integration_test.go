//go:build integration

package tests

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"hoopagate/internal/age"
	"hoopagate/internal/domain"
	"hoopagate/internal/engine"
	"hoopagate/internal/jsonx"
)

const databaseEnv = "HOOPAGATE_TEST_DATABASE_URL"

func TestIntegration(t *testing.T) {
	dsn := os.Getenv(databaseEnv)
	if dsn == "" {
		t.Skipf("не задана переменная %s со строкой подключения к базе", databaseEnv)
	}

	ctx := context.Background()

	registry, err := domain.LoadDir(filepath.Join("..", "domains"))
	require.NoError(t, err)

	executor, err := age.NewExecutor(ctx, dsn, age.Options{PoolSize: 2, StatementTimeout: time.Minute})
	require.NoError(t, err)

	t.Cleanup(executor.Close)

	core := engine.New(registry, executor, engine.Options{MaxRows: 1000, Timeout: 30 * time.Second})

	var outcomes []outcome

	for _, s := range scenarios {
		t.Run(s.name(), func(t *testing.T) {
			o := outcome{s: s}
			// Строка попадает в итоговую таблицу, даже если проверка оборвалась ошибкой.
			defer func() { outcomes = append(outcomes, o) }()

			started := time.Now()
			results, err := core.Query(ctx, s.graph, decodeQuery(t, s))
			o.elapsed = time.Since(started)
			o.err = err
			require.NoError(t, err)

			payload, err := jsonx.Marshal(struct {
				Results []*jsonx.Map `json:"results"`
			}{results})
			require.NoError(t, err)

			got, err := rows(payload)
			require.NoError(t, err)

			o.got = got
			o.ok = assert.ElementsMatch(t, s.rows, got)
		})
	}

	publish(t, outcomes)
}

func rows(payload []byte) ([]string, error) {
	var reply struct {
		Results []struct {
			Target map[string]any   `json:"target"`
			Steps  []map[string]any `json:"steps"`
		} `json:"results"`
	}

	if err := json.Unmarshal(payload, &reply); err != nil {
		return nil, err
	}

	out := make([]string, 0, len(reply.Results))

	for _, r := range reply.Results {
		var keys []string

		if r.Steps != nil {
			for _, step := range r.Steps {
				if key := keyOf(step["target"]); key != "" {
					keys = append(keys, key)
				}
			}
		} else if key := keyOf(r.Target); key != "" {
			keys = append(keys, key)
		}

		out = append(out, strings.Join(keys, "|"))
	}

	return out, nil
}

func keyOf(target any) string {
	vertex, ok := target.(map[string]any)
	if !ok {
		return ""
	}

	properties, ok := vertex["properties"].(map[string]any)
	if !ok {
		return ""
	}

	for _, name := range []string{"num", "code", "id"} {
		if value, ok := properties[name].(string); ok {
			return value
		}
	}

	return ""
}
