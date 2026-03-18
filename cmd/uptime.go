package cmd

import (
	"fmt"

	"github.com/Amin-MAG/uptime-kuma-analyzer/internal/analyzer"
	"github.com/spf13/cobra"
)

var uptimePeriod string

var uptimeCmd = &cobra.Command{
	Use:   "uptime",
	Short: "Show uptime percentages for all monitors",
	RunE: func(cmd *cobra.Command, args []string) error {
		ds, err := newDataSource()
		if err != nil {
			return err
		}
		defer ds.Close()

		a := analyzer.New(ds)
		report, err := a.UptimeReport(uptimePeriod)
		if err != nil {
			return err
		}

		fmt.Print(report)
		return nil
	},
}

func init() {
	uptimeCmd.Flags().StringVarP(&uptimePeriod, "period", "p", "all", "time period: 24h, 7d, 30d, 90d, all")
	rootCmd.AddCommand(uptimeCmd)
}
