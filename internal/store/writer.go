package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"go.uber.org/zap"

	"github.com/tupyy/rvtools-job-parser/internal/model"
	"github.com/tupyy/rvtools-job-parser/internal/s3"
)

type Writer interface {
	Write(ctx context.Context, result *model.Result) error
}

type StdoutWriter struct{}

func NewStdoutWriter() *StdoutWriter {
	return &StdoutWriter{}
}

func (w *StdoutWriter) Write(_ context.Context, result *model.Result) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal result: %w", err)
	}
	_, err = fmt.Fprintln(os.Stdout, string(data))
	return err
}

type DiskWriter struct {
	path string
}

func NewDiskWriter(path string) *DiskWriter {
	return &DiskWriter{path: path}
}

func (w *DiskWriter) Write(_ context.Context, result *model.Result) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal result: %w", err)
	}
	if err := os.WriteFile(w.path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write to %s: %w", w.path, err)
	}
	return nil
}

type S3Writer struct {
	client *s3.Client
	path   string
}

func NewS3Writer(client *s3.Client, path string) *S3Writer {
	return &S3Writer{client: client, path: path}
}

func (w *S3Writer) Write(ctx context.Context, result *model.Result) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal result: %w", err)
	}

	tmp, err := os.CreateTemp("", "rvtools-output-*.json")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	tmp.Close()

	zap.S().Infow("uploading result to S3", "path", w.path)
	if err := w.client.Upload(ctx, tmp.Name(), w.path); err != nil {
		return fmt.Errorf("upload to S3: %w", err)
	}
	return nil
}
