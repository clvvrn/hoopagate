package age

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hoopagate/internal/jsonx"
	"hoopagate/internal/result"
)

type Options struct {
	PoolSize         int
	StatementTimeout time.Duration
}

type Executor struct {
	pool *pgxpool.Pool
}

func NewExecutor(ctx context.Context, dsn string, options Options) (*Executor, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	config.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	config.MaxConns = int32(options.PoolSize)
	config.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		statements := []string{"LOAD 'age'", `SET search_path = ag_catalog, "$user", public`}
		if options.StatementTimeout > 0 {
			statements = append(statements, fmt.Sprintf("SET statement_timeout = %d", options.StatementTimeout.Milliseconds()))
		}

		for _, statement := range statements {
			if _, err := conn.Exec(ctx, statement); err != nil {
				return err
			}
		}

		return nil
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	return &Executor{pool}, nil
}

func (e *Executor) Close() {
	e.pool.Close()
}

func (e *Executor) Ping(ctx context.Context) error {
	return e.pool.Ping(ctx)
}

func (e *Executor) Run(ctx context.Context, sql string, params *jsonx.Map, columns []string) ([]result.Row, error) {
	conn, err := e.pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}

	defer conn.Release()

	prepare, execute, args := "PREPARE q AS ", "EXECUTE q", []any{}

	if params.Len() > 0 {
		encoded, err := jsonx.Marshal(params)
		if err != nil {
			return nil, err
		}

		prepare, execute, args = "PREPARE q(agtype) AS ", "EXECUTE q($1)", []any{string(encoded)}
	}

	if _, err := conn.Exec(ctx, prepare+sql); err != nil {
		return nil, err
	}

	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()

		if _, err := conn.Exec(cleanup, "DEALLOCATE q"); err != nil {
			conn.Hijack().Close(cleanup)
		}
	}()

	rows, err := conn.Query(ctx, execute, args...)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	results := []result.Row{}

	for rows.Next() {
		values := rows.RawValues()
		if len(values) != len(columns) {
			return nil, fmt.Errorf("база вернула %d колонок вместо %d", len(values), len(columns))
		}

		row := result.Row{}

		for i, name := range columns {
			if values[i] == nil {
				row[name] = nil
				continue
			}

			if row[name], err = parse(string(values[i])); err != nil {
				return nil, fmt.Errorf("колонка %s: %w", name, err)
			}
		}

		results = append(results, row)
	}

	return results, rows.Err()
}

func (e *Executor) Labels(ctx context.Context, graph string) (vertices, edges []string, found bool, err error) {
	var exists bool

	err = e.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM ag_catalog.ag_graph WHERE name = $1)", graph).Scan(&exists)
	if err != nil || !exists {
		return nil, nil, false, err
	}

	rows, err := e.pool.Query(ctx, `SELECT l.name::text, l.kind::text
		FROM ag_catalog.ag_label l JOIN ag_catalog.ag_graph g ON g.graphid = l.graph
		WHERE g.name = $1 AND l.name NOT IN ('_ag_label_vertex', '_ag_label_edge')`, graph)
	if err != nil {
		return nil, nil, true, err
	}

	defer rows.Close()

	for rows.Next() {
		var name, kind string
		if err := rows.Scan(&name, &kind); err != nil {
			return nil, nil, true, err
		}

		if kind == "e" {
			edges = append(edges, name)
		} else {
			vertices = append(vertices, name)
		}
	}

	return vertices, edges, true, rows.Err()
}

func (e *Executor) Connections(ctx context.Context, graph, edge string) ([][2]string, error) {
	text := fmt.Sprintf("MATCH (a)-[r:%s]->(b) RETURN DISTINCT label(a) AS a, label(b) AS b", edge)

	rows, err := e.Run(ctx, cypherSQL(graph, text, "a", "b"), jsonx.NewMap(), []string{"a", "b"})
	if err != nil {
		return nil, err
	}

	pairs := make([][2]string, 0, len(rows))

	for _, row := range rows {
		from, fromOK := row["a"].(string)
		to, toOK := row["b"].(string)

		if !fromOK || !toOK {
			return nil, fmt.Errorf("ребро %s: метки концов не строки: %v", edge, row)
		}

		pairs = append(pairs, [2]string{from, to})
	}

	return pairs, nil
}

func cypherSQL(graph, text string, columns ...string) string {
	return fmt.Sprintf("SELECT * FROM cypher('%s', $$ %s $$) AS (%s agtype)", graph, text, strings.Join(columns, " agtype, "))
}
