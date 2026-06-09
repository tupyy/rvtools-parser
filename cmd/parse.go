package cmd

import (
	"context"
	"errors"
	"fmt"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/go-extras/cobraflags"
	"github.com/spf13/cobra"
	"go.uber.org/zap"

	"github.com/tupyy/rvtools-job-parser/internal/config"
	"github.com/tupyy/rvtools-job-parser/internal/s3"
	"github.com/tupyy/rvtools-job-parser/internal/service"
	"github.com/tupyy/rvtools-job-parser/internal/store"
)

func NewParseCommand(cfg *config.Configuration) *cobra.Command {
	var outputFile string

	parseCmd := &cobra.Command{
		Use:   "parse <file> [file...]",
		Short: "Parse one or more RVTools export files",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runParse(cmd, args, cfg, outputFile)
		},
	}

	parseCmd.Flags().StringVarP(&outputFile, "output", "o", "", "output file path (default: stdout)")
	parseCmd.Flags().StringVar(&cfg.Parser.OpaPoliciesFolder, "opa-policies-folder", cfg.Parser.OpaPoliciesFolder, "path to OPA policies folder")
	parseCmd.Flags().StringVar(&cfg.S3.ClientID, "s3-client-id", cfg.S3.ClientID, "S3 client ID for accessing S3 buckets")
	parseCmd.Flags().StringVar(&cfg.S3.ClientSecret, "s3-client-secret", cfg.S3.ClientSecret, "S3 client secret for accessing S3 buckets")
	parseCmd.Flags().StringVar(&cfg.S3.Endpoint, "s3-endpoint", cfg.S3.Endpoint, "S3 endpoint URL for S3-compatible stores")
	parseCmd.Flags().StringVar(&cfg.Parser.DataFolder, "data-folder", cfg.Parser.DataFolder, "path to persistent data folder for the database")

	cobraflags.CobraOnInitialize("PARSER", parseCmd)

	return parseCmd
}

func runParse(_ *cobra.Command, args []string, cfg *config.Configuration, outputFile string) error {
	needsS3 := strings.HasPrefix(outputFile, "s3://")
	for _, arg := range args {
		if strings.HasPrefix(arg, "s3://") {
			needsS3 = true
			break
		}
	}

	var s3Client *s3.Client
	if needsS3 {
		if cfg.S3.ClientID == "" || cfg.S3.ClientSecret == "" {
			return errors.New("--s3-client-id and --s3-client-secret are required for S3 paths")
		}
		var err error
		s3Client, err = s3.NewClient(cfg.S3)
		if err != nil {
			return fmt.Errorf("init S3 client: %w", err)
		}
	}

	s3Input := hasS3Input(args)
	diskInput := hasDiskInput(args)
	if s3Input && diskInput {
		return errors.New("mixed S3 and local inputs are not supported; use only one type")
	}

	var reader store.ReaderCloser
	if s3Input {
		reader = store.NewS3Reader(s3Client)
	} else {
		reader = store.NewDiskReader()
	}

	// Build writer
	var writer store.Writer
	switch {
	case outputFile == "":
		writer = store.NewStdoutWriter()
	case strings.HasPrefix(outputFile, "s3://"):
		writer = store.NewS3Writer(s3Client, outputFile)
	default:
		writer = store.NewDiskWriter(outputFile)
	}

	dbPath := ":memory:"
	if cfg.Parser.DataFolder != "" {
		dbPath = filepath.Join(cfg.Parser.DataFolder, "parser.duckdb")
	} else {
		zap.S().Warn("data-folder not set, using in-memory database (data will not persist)")
	}

	st, err := store.New(dbPath, reader, writer)
	if err != nil {
		return fmt.Errorf("init store: %w", err)
	}
	defer st.Close()

	parser, err := service.NewParser(st.DB(), cfg.Parser.OpaPoliciesFolder)
	if err != nil {
		return fmt.Errorf("init parser: %w", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	orch := service.NewOrchestrator(parser, st)
	return orch.Run(ctx, args)
}

func hasS3Input(args []string) bool {
	for _, arg := range args {
		if strings.HasPrefix(arg, "s3://") {
			return true
		}
	}
	return false
}

func hasDiskInput(args []string) bool {
	for _, arg := range args {
		if !strings.HasPrefix(arg, "s3://") {
			return true
		}
	}
	return false
}
