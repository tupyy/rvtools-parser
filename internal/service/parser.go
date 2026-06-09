package service

import (
	"context"
	"database/sql"
	"fmt"

	"go.uber.org/zap"

	"github.com/kubev2v/migration-planner/pkg/duckdb_parser"
	"github.com/kubev2v/migration-planner/pkg/opa"
	"github.com/kubev2v/migration-planner/pkg/store"

	"github.com/tupyy/rvtools-job-parser/internal/model"
)

type Parser struct {
	parser *duckdb_parser.Parser
}

func NewParser(db *sql.DB, opaPoliciesFolder string) (*Parser, error) {
	var validator duckdb_parser.Validator
	if opaPoliciesFolder != "" {
		v, err := opa.NewValidatorFromDir(opaPoliciesFolder)
		if err != nil {
			return nil, fmt.Errorf("init OPA validator: %w", err)
		}
		validator = v
	}

	qi := store.NewQueryInterceptor(db)
	p := duckdb_parser.New(qi, validator)

	return &Parser{parser: p}, nil
}

func (p *Parser) Parse(ctx context.Context, localPath string) (*model.Result, error) {
	zap.S().Infow("ingesting rvtools file", "path", localPath)

	if err := p.parser.Init(); err != nil {
		return nil, fmt.Errorf("init parser schema: %w", err)
	}

	validationResult, err := p.parser.IngestRvTools(ctx, localPath)
	if err != nil {
		return nil, fmt.Errorf("ingest rvtools: %w", err)
	}

	result := &model.Result{}

	for _, e := range validationResult.Errors {
		result.Errors = append(result.Errors, e.Message)
	}
	for _, w := range validationResult.Warnings {
		result.Warnings = append(result.Warnings, w.Message)
		zap.S().Warnw("validation warning", "message", w.Message, "table", w.Table)
	}

	if validationResult.HasErrors() {
		return result, nil
	}

	inv, err := p.parser.BuildInventory(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("build inventory: %w", err)
	}

	result.Inventory = inv
	return result, nil
}

