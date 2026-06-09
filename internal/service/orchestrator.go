package service

import (
	"context"
	"fmt"

	"github.com/kubev2v/migration-planner/pkg/inventory"
	"go.uber.org/zap"

	"github.com/tupyy/rvtools-job-parser/internal/model"
	"github.com/tupyy/rvtools-job-parser/internal/store"
)

type Orchestrator struct {
	parser *Parser
	store  *store.Store
}

func NewOrchestrator(parser *Parser, store *store.Store) *Orchestrator {
	return &Orchestrator{
		parser: parser,
		store:  store,
	}
}

func (o *Orchestrator) Run(ctx context.Context, inputPaths []string) error {
	defer o.store.CloseReader()

	var inventories []inventory.Inventory
	result := &model.Result{}

	for i, path := range inputPaths {
		localPath, err := o.store.Resolve(ctx, path)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: resolve: %s", path, err))
			zap.S().Warnw("failed to resolve input, skipping", "input", path, "error", err)
			continue
		}

		zap.S().Infow("resolved input", "input", path, "local_path", localPath)

		fileResult, err := o.parser.Parse(ctx, localPath)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: parse: %s", path, err))
			zap.S().Warnw("failed to parse input, skipping", "input", path, "error", err)
		} else {
			for _, e := range fileResult.Errors {
				result.Errors = append(result.Errors, fmt.Sprintf("%s: %s", path, e))
			}
			for _, w := range fileResult.Warnings {
				result.Warnings = append(result.Warnings, fmt.Sprintf("%s: %s", path, w))
			}

			if fileResult.Inventory != nil {
				inventories = append(inventories, *fileResult.Inventory)
			}
		}

		if i < len(inputPaths)-1 {
			if err := o.store.Reset(); err != nil {
				return fmt.Errorf("reset store: %w", err)
			}
		}
	}

	if len(inventories) == 1 {
		result.Inventory = &inventories[0]
	} else if len(inventories) > 1 {
		merged := MergeInventories(inventories)
		result.Inventory = &merged
	}

	return o.store.WriteResult(ctx, result)
}
