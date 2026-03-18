package cmd

import (
	"fmt"
	"strings"

	"github.com/Amin-MAG/uptime-kuma-analyzer/internal/analyzer"
	"github.com/spf13/cobra"
)

var incidentMonitorID int

var incidentsCmd = &cobra.Command{
	Use:   "incidents",
	Short: "Show downtime incidents",
	RunE: func(cmd *cobra.Command, args []string) error {
		ds, err := newDataSource()
		if err != nil {
			return err
		}
		defer ds.Close()

		a := analyzer.New(ds)
		incidents, err := a.IncidentReport(incidentMonitorID)
		if err != nil {
			return err
		}

		if len(incidents) == 0 {
			fmt.Println("No incidents found.")
			return nil
		}

		showMonitor := incidentMonitorID == 0

		fmt.Printf("Incidents (%d total)\n", len(incidents))
		if showMonitor {
			fmt.Println(strings.Repeat("─", 110))
			fmt.Printf("%-25s %-20s %-20s %-15s %s\n", "Monitor", "Start", "End", "Duration", "Message")
			fmt.Println(strings.Repeat("─", 110))
		} else {
			fmt.Println(strings.Repeat("─", 90))
			fmt.Printf("%-20s %-20s %-15s %s\n", "Start", "End", "Duration", "Message")
			fmt.Println(strings.Repeat("─", 90))
		}

		for _, inc := range incidents {
			if showMonitor {
				name := inc.MonitorName
				if len(name) > 25 {
					name = name[:22] + "..."
				}
				fmt.Printf("%-25s %-20s %-20s %-15s %s\n",
					name,
					inc.StartTime.Format("2006-01-02 15:04:05"),
					inc.EndTime.Format("2006-01-02 15:04:05"),
					formatDuration(inc.Duration),
					inc.Message)
			} else {
				fmt.Printf("%-20s %-20s %-15s %s\n",
					inc.StartTime.Format("2006-01-02 15:04:05"),
					inc.EndTime.Format("2006-01-02 15:04:05"),
					formatDuration(inc.Duration),
					inc.Message)
			}
		}

		return nil
	},
}

func init() {
	incidentsCmd.Flags().IntVarP(&incidentMonitorID, "monitor", "m", 0, "filter by monitor ID (0 = all)")
	rootCmd.AddCommand(incidentsCmd)
}
