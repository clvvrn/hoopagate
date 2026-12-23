package engine

import (
	"context"
	"errors"
	"fmt"
	"time"

	"hoopagate/internal/cypher"
	"hoopagate/internal/domain"
	"hoopagate/internal/jsonx"
	"hoopagate/internal/query"
	"hoopagate/internal/result"
)

var (
	ErrUnknownGraph = errors.New("граф не описан")
	ErrDatabase     = errors.New("база недоступна или отклонила запрос")
	ErrResponse     = errors.New("ответ базы не разобран")
)

type Runner interface {
	Run(ctx context.Context, sql string, params *jsonx.Map, columns []string) ([]result.Row, error)
}

type Translation struct {
	Query     *query.Query
	Statement cypher.Statement
	SQL       string
	Domain    *domain.Domain
}

type Pinger interface {
	Ping(ctx context.Context) error
}

type Options struct {
	MaxRows int
	Timeout time.Duration
}

type Engine struct {
	registry *domain.Registry
	runner   Runner
	options  Options
}

func New(registry *domain.Registry, runner Runner, options Options) *Engine {
	return &Engine{registry, runner, options}
}

func (e *Engine) Ping(ctx context.Context) error {
	if pinger, ok := e.runner.(Pinger); ok {
		return pinger.Ping(ctx)
	}

	return nil
}

func (e *Engine) Translate(graph string, raw any) (*Translation, error) {
	d, ok := e.registry.Get(graph)
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownGraph, graph)
	}

	q, err := query.Parse(raw, d)
	if err != nil {
		return nil, err
	}

	if q.Limit > e.options.MaxRows {
		return nil, &query.InvalidError{Message: fmt.Sprintf("limit: не больше %d", e.options.MaxRows)}
	}

	if q.Limit == 0 {
		q.Limit = e.options.MaxRows
	}

	statement := cypher.Build(q)

	return &Translation{q, statement, cypher.SQL(d.Graph, statement), d}, nil
}

func (e *Engine) Query(ctx context.Context, graph string, raw any) ([]*jsonx.Map, error) {
	t, err := e.Translate(graph, raw)
	if err != nil {
		return nil, err
	}

	if e.options.Timeout > 0 {
		var cancel context.CancelFunc

		ctx, cancel = context.WithTimeout(ctx, e.options.Timeout)
		defer cancel()
	}

	rows, err := e.runner.Run(ctx, t.SQL, t.Statement.Params, t.Statement.Columns)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDatabase, err)
	}

	results, err := result.Assemble(t.Query, t.Domain, rows)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrResponse, err)
	}

	return results, nil
}
