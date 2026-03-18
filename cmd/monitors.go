package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var monitorsCmd = &cobra.Command{
	Use:   "monitors",
	Short: "List all monitors with basic stats",
	RunE: func(cmd *cobra.Command, args []string) error {
		ds, err := newDataSource()
		if err != nil {
			return err
		}
		defer ds.Close()

		monitors, err := ds.GetMonitors()
		if err != nil {
			return err
		}

		fmt.Println(strings.Repeat("─", 100))
		fmt.Printf("%-4s %-25s %-8s %-10s %-10s %s\n", "ID", "Name", "Active", "Type", "Interval", "URL")
		fmt.Println(strings.Repeat("─", 100))
		for _, m := range monitors {
			active := "yes"
			if !m.Active {
				active = "no"
			}
			name := m.Name
			if len(name) > 25 {
				name = name[:22] + "..."
			}
			fmt.Printf("%-4d %-25s %-8s %-10s %-10s %s\n",
				m.ID, name, active, m.Type,
				fmt.Sprintf("%ds", m.Interval), m.URL)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(monitorsCmd)
}
