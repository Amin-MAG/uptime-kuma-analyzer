package cmd

import (
	"fmt"
	"strconv"

	"github.com/Amin-MAG/uptime-kuma-analyzer/internal/analyzer"
	"github.com/spf13/cobra"
)

var responseTimesCmd = &cobra.Command{
	Use:   "response-times [monitor-id|all]",
	Short: "Show daily response time analysis for a monitor or all monitors",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ds, err := newDataSource()
		if err != nil {
			return err
		}
		defer ds.Close()

		a := analyzer.New(ds)

		if args[0] == "all" {
			report, err := a.ResponseTimeAnalysisAll()
			if err != nil {
				return err
			}
			fmt.Print(report)
			return nil
		}

		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid argument: %s (use a monitor ID or 'all')", args[0])
		}

		report, err := a.ResponseTimeAnalysis(id)
		if err != nil {
			return err
		}

		fmt.Print(report)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(responseTimesCmd)
}
