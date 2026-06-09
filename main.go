package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"go.uber.org/zap"

	"github.com/tupyy/rvtools-job-parser/cmd"
	"github.com/tupyy/rvtools-job-parser/internal/config"
	"github.com/tupyy/rvtools-job-parser/pkg/logger"
)

var version = "dev"

func main() {
	cfg := config.New()
	cfg.Parser.Version = version

	rootCmd := &cobra.Command{
		Use:     "rvtools-job-parser",
		Short:   "Parse RVTools export files",
		Version: version,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			log := logger.Init(cfg.LogFormat, cfg.LogLevel)
			zap.ReplaceGlobals(log)
			return nil
		},
	}

	rootCmd.PersistentFlags().StringVar(&cfg.LogFormat, "log-format", cfg.LogFormat, "log format: console or json")
	rootCmd.PersistentFlags().StringVar(&cfg.LogLevel, "log-level", cfg.LogLevel, "log level: debug, info, warn, error")

	rootCmd.AddCommand(cmd.NewParseCommand(cfg))

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
