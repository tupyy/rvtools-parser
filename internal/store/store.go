package store

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/duckdb/duckdb-go/v2"

	"github.com/tupyy/rvtools-job-parser/internal/model"
)

type Store struct {
	db     *sql.DB
	reader ReaderCloser
	writer Writer
}

func New(dbPath string, reader ReaderCloser, writer Writer) (*Store, error) {
	conn, err := sql.Open("duckdb", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open duckdb: %w", err)
	}

	conn.SetMaxOpenConns(1)

	if err := conn.Ping(); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("ping duckdb: %w", err)
	}

	return &Store{db: conn, reader: reader, writer: writer}, nil
}

func (s *Store) DB() *sql.DB {
	return s.db
}

func (s *Store) Resolve(ctx context.Context, path string) (string, error) {
	return s.reader.Read(ctx, path)
}

func (s *Store) CloseReader() error {
	return s.reader.Close()
}

func (s *Store) WriteResult(ctx context.Context, result *model.Result) error {
	return s.writer.Write(ctx, result)
}

func (s *Store) Reset() error {
	rows, err := s.db.Query("SELECT table_name FROM information_schema.tables WHERE table_schema = 'main'")
	if err != nil {
		return fmt.Errorf("list tables: %w", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return fmt.Errorf("scan table name: %w", err)
		}
		tables = append(tables, name)
	}

	for range len(tables) {
		var remaining []string
		for _, t := range tables {
			if _, err := s.db.Exec("DROP TABLE IF EXISTS " + t); err != nil {
				remaining = append(remaining, t)
			}
		}
		if len(remaining) == 0 {
			return nil
		}
		if len(remaining) == len(tables) {
			return fmt.Errorf("cannot drop tables: %v", remaining)
		}
		tables = remaining
	}
	return nil
}

func (s *Store) Close() error {
	return s.db.Close()
}
