package cmd

import (
	"fmt"
	"strings"

	"github.com/Amin-MAG/uptime-kuma-analyzer/internal/analyzer"
	"github.com/spf13/cobra"
)

var summaryCmd = &cobra.Command{
	Use:   "summary",
	Short: "Show an overall summary of all monitors",
	RunE: func(cmd *cobra.Command, args []string) error {
		ds, err := newDataSource()
		if err != nil {
			return err
		}
		defer ds.Close()

		a := analyzer.New(ds)
		s, err := a.OverallSummary()
		if err != nil {
			return err
		}

		fmt.Println("╔══════════════════════════════════════════════════════════════╗")
		fmt.Println("║              Uptime Kuma - Monitoring Summary               ║")
		fmt.Println("╚══════════════════════════════════════════════════════════════╝")
		fmt.Println()
		fmt.Printf("  Monitors:       %d total, %d active\n", s.TotalMonitors, s.ActiveMonitors)
		fmt.Printf("  Heartbeats:     %d total\n", s.TotalHeartbeats)
		fmt.Printf("  Data Range:     %s to %s\n", s.DataFrom.Format("2006-01-02 15:04"), s.DataTo.Format("2006-01-02 15:04"))
		fmt.Printf("  Overall Uptime: %.2f%%\n", s.OverallUptime)
		fmt.Printf("  Total Incidents: %d\n", s.TotalIncidents)
		fmt.Println()

		w := 120
		fmt.Println(strings.Repeat("─", w))
		fmt.Printf("  %-4s %-22s %-8s %10s %10s %10s %10s %10s %-15s\n",
			"ID", "Name", "Active", "Uptime %", "Up (hrs)", "Down (hrs)", "Avg Ping", "Incidents", "Tags")
		fmt.Println(strings.Repeat("─", w))
		for _, ms := range s.MonitorSummaries {
			active := "yes"
			if !ms.Monitor.Active {
				active = "no"
			}
			tags := strings.Join(ms.Tags, ", ")
			name := ms.Monitor.Name
			if len(name) > 22 {
				name = name[:19] + "..."
			}
			fmt.Printf("  %-4d %-22s %-8s %9.2f%% %10.1f %10.1f %8.0f ms %10d %-15s\n",
				ms.Monitor.ID, name, active, ms.UptimePct,
				ms.UptimeHours, ms.DowntimeHours, ms.AvgPing,
				ms.IncidentCount, tags)
		}
		fmt.Println()

		tagSummaries, err := a.TagSummaries()
		if err != nil {
			return err
		}

		if len(tagSummaries) > 0 {
			fmt.Println("  Summary by Tag")
			fmt.Println(strings.Repeat("─", w))
			fmt.Printf("  %-15s %10s %10s %10s %10s %10s %10s\n",
				"Tag", "Monitors", "Uptime %", "Up (hrs)", "Down (hrs)", "Avg Ping", "Incidents")
			fmt.Println(strings.Repeat("─", w))
			for _, ts := range tagSummaries {
				fmt.Printf("  %-15s %10d %9.2f%% %10.1f %10.1f %8.0f ms %10d\n",
					ts.Name, ts.MonitorCount, ts.UptimePct,
					ts.UptimeHours, ts.DowntimeHours, ts.AvgPing, ts.IncidentCount)
			}
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(summaryCmd)
}
