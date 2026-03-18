package cmd

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Amin-MAG/uptime-kuma-analyzer/internal/analyzer"
	"github.com/spf13/cobra"
)

var monitorCmd = &cobra.Command{
	Use:   "monitor [id]",
	Short: "Show detailed stats for a specific monitor",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid monitor ID: %s", args[0])
		}

		ds, err := newDataSource()
		if err != nil {
			return err
		}
		defer ds.Close()

		a := analyzer.New(ds)
		s, err := a.MonitorDetail(id)
		if err != nil {
			return err
		}

		fmt.Printf("╔══════════════════════════════════════════════════════════════╗\n")
		fmt.Printf("║  Monitor: %-49s ║\n", s.Monitor.Name)
		fmt.Printf("╚══════════════════════════════════════════════════════════════╝\n")
		fmt.Println()

		status := map[int]string{0: "Pending", 1: "Up", 2: "Down", 3: "Maintenance"}
		fmt.Printf("  ID:             %d\n", s.Monitor.ID)
		fmt.Printf("  URL:            %s\n", s.Monitor.URL)
		fmt.Printf("  Type:           %s\n", s.Monitor.Type)
		fmt.Printf("  Interval:       %ds\n", s.Monitor.Interval)
		fmt.Printf("  Active:         %v\n", s.Monitor.Active)
		fmt.Printf("  Current Status: %s\n", status[s.CurrentStatus])
		if len(s.Tags) > 0 {
			fmt.Printf("  Tags:           %s\n", strings.Join(s.Tags, ", "))
		}
		fmt.Println()

		fmt.Println("  Availability")
		fmt.Println("  " + strings.Repeat("─", 40))
		fmt.Printf("  Total Checks:   %d\n", s.TotalChecks)
		fmt.Printf("  Up:             %d checks (%.1f hrs)\n", s.UpCount, s.UptimeHours)
		fmt.Printf("  Down:           %d checks (%.1f hrs)\n", s.DownCount, s.DowntimeHours)
		fmt.Printf("  Uptime:         %.4f%%\n", s.UptimePct)
		fmt.Printf("  Incidents:      %d\n", s.IncidentCount)
		fmt.Printf("  First Seen:     %s\n", s.FirstSeen.Format("2006-01-02 15:04:05"))
		fmt.Printf("  Last Seen:      %s\n", s.LastSeen.Format("2006-01-02 15:04:05"))
		fmt.Println()

		fmt.Println("  Response Times")
		fmt.Println("  " + strings.Repeat("─", 40))
		fmt.Printf("  Average:        %.0f ms\n", s.AvgPing)
		fmt.Printf("  Min:            %.0f ms\n", s.MinPing)
		fmt.Printf("  Max:            %.0f ms\n", s.MaxPing)
		fmt.Printf("  P95:            %.0f ms\n", s.P95Ping)
		fmt.Println()

		if len(s.Incidents) > 0 {
			fmt.Printf("  Incidents (%d total)\n", len(s.Incidents))
			fmt.Println("  " + strings.Repeat("─", 58))
			fmt.Printf("  %-20s %-20s %-15s\n", "Start", "End", "Duration")
			fmt.Println("  " + strings.Repeat("─", 58))
			limit := len(s.Incidents)
			if limit > 20 {
				limit = 20
			}
			for i := len(s.Incidents) - 1; i >= len(s.Incidents)-limit; i-- {
				inc := s.Incidents[i]
				fmt.Printf("  %-20s %-20s %-15s\n",
					inc.StartTime.Format("2006-01-02 15:04"),
					inc.EndTime.Format("2006-01-02 15:04"),
					formatDuration(inc.Duration))
			}
			if len(s.Incidents) > 20 {
				fmt.Printf("  ... and %d more incidents\n", len(s.Incidents)-20)
			}
		} else {
			fmt.Println("  No incidents detected.")
		}

		return nil
	},
}

func formatDuration(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm %ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

func init() {
	rootCmd.AddCommand(monitorCmd)
}
