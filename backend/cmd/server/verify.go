package main

import (
	"context"
	"fmt"
	"time"

	"hoopagate/internal/age"
	"hoopagate/internal/domain"
)

func verifyDomains(ctx context.Context, registry *domain.Registry, executor *age.Executor) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	for _, d := range registry.All() {
		if err := verifyDomain(ctx, d, executor); err != nil {
			return err
		}
	}

	return nil
}

func verifyDomain(ctx context.Context, d *domain.Domain, executor *age.Executor) error {
	vertices, edges, found, err := executor.Labels(ctx, d.Graph)
	if err != nil {
		return fmt.Errorf("граф %q: не удалось прочитать метки из базы: %w", d.Graph, err)
	}

	if !found {
		return fmt.Errorf("граф %q описан в каталоге доменов, но не создан в базе: выполните его SQL-скрипты или уберите описание", d.Graph)
	}

	if err := d.Verify(vertices, edges); err != nil {
		return err
	}

	for _, edge := range d.EdgeLabels() {
		pairs, err := executor.Connections(ctx, d.Graph, edge)
		if err != nil {
			return fmt.Errorf("граф %q: не удалось прочитать связки ребра %s: %w", d.Graph, edge, err)
		}

		if err := d.VerifyConnections(edge, pairs); err != nil {
			return err
		}
	}

	return nil
}
