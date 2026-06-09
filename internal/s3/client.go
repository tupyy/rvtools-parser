package s3

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/tupyy/rvtools-job-parser/internal/config"
)

type Client struct {
	client *s3.Client
}

func NewClient(cfg config.S3) (*Client, error) {
	opts := s3.Options{
		Credentials: credentials.NewStaticCredentialsProvider(cfg.ClientID, cfg.ClientSecret, ""),
		Region:      "us-east-1",
	}

	if cfg.Endpoint != "" {
		opts.BaseEndpoint = aws.String(cfg.Endpoint)
		opts.UsePathStyle = true
	}

	return &Client{client: s3.New(opts)}, nil
}

func (c *Client) Download(ctx context.Context, s3Path string, dest string) error {
	bucket, key, err := parsePath(s3Path)
	if err != nil {
		return err
	}

	out, err := c.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("get object %s/%s: %w", bucket, key, err)
	}
	defer out.Body.Close()

	f, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("create file %s: %w", dest, err)
	}
	defer f.Close()

	if _, err := io.Copy(f, out.Body); err != nil {
		return fmt.Errorf("write to %s: %w", dest, err)
	}

	return nil
}

func (c *Client) Upload(ctx context.Context, localPath string, s3Path string) error {
	bucket, key, err := parsePath(s3Path)
	if err != nil {
		return err
	}

	f, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("open file %s: %w", localPath, err)
	}
	defer f.Close()

	_, err = c.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   f,
	})
	if err != nil {
		return fmt.Errorf("put object %s/%s: %w", bucket, key, err)
	}

	return nil
}

func parsePath(s3Path string) (bucket, key string, err error) {
	u, err := url.Parse(s3Path)
	if err != nil || u.Scheme != "s3" {
		return "", "", fmt.Errorf("invalid S3 path %q: expected s3://bucket/key", s3Path)
	}
	bucket = u.Host
	key = strings.TrimPrefix(u.Path, "/")
	if bucket == "" || key == "" {
		return "", "", fmt.Errorf("invalid S3 path %q: bucket and key required", s3Path)
	}
	return bucket, key, nil
}
