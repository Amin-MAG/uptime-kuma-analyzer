package cmd

import (
	"fmt"
	"os"

	"github.com/Amin-MAG/uptime-kuma-analyzer/internal/datasource"
	"github.com/spf13/cobra"
)

var dbPath string

var rootCmd = &cobra.Command{
	Use:   "uptime-analyzer",
	Short: "Analyze Uptime Kuma monitoring data",
	Long:  "A CLI tool to analyze and summarize monitoring data from an Uptime Kuma SQLite database.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&dbPath, "db", "d", "kuma.db", "path to the Uptime Kuma SQLite database")
}

func newDataSource() (datasource.DataSource, error) {
	return datasource.NewSQLiteSource(dbPath)
}
