package store

import (
	"context"
	"fmt"
	"os"

	"go.uber.org/zap"

	"github.com/tupyy/rvtools-job-parser/internal/s3"
)

type ReaderCloser interface {
	Read(ctx context.Context, path string) (localPath string, err error)
	Close() error
}

type DiskReader struct{}

func NewDiskReader() *DiskReader {
	return &DiskReader{}
}

func (r *DiskReader) Read(_ context.Context, path string) (string, error) {
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("cannot access file %q: %w", path, err)
	}
	return path, nil
}

func (r *DiskReader) Close() error {
	return nil
}

type S3Reader struct {
	client    *s3.Client
	tempFiles []string
}

func NewS3Reader(client *s3.Client) *S3Reader {
	return &S3Reader{client: client}
}

func (r *S3Reader) Read(ctx context.Context, path string) (string, error) {
	zap.S().Infow("downloading from S3", "path", path)

	tmp, err := os.CreateTemp("", "rvtools-*.xlsx")
	if err != nil {
		return "", fmt.Errorf("create temp file: %w", err)
	}
	tmp.Close()

	if err := r.client.Download(ctx, path, tmp.Name()); err != nil {
		os.Remove(tmp.Name())
		return "", fmt.Errorf("download %q: %w", path, err)
	}

	r.tempFiles = append(r.tempFiles, tmp.Name())
	return tmp.Name(), nil
}

func (r *S3Reader) Close() error {
	for _, f := range r.tempFiles {
		os.Remove(f)
		zap.S().Debugw("cleaned up temp file", "path", f)
	}
	r.tempFiles = nil
	return nil
}
