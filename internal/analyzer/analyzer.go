package analyzer

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/Amin-MAG/uptime-kuma-analyzer/internal/datasource"
	"github.com/Amin-MAG/uptime-kuma-analyzer/internal/models"
)

type Analyzer struct {
	ds datasource.DataSource
}

func New(ds datasource.DataSource) *Analyzer {
	return &Analyzer{ds: ds}
}

func (a *Analyzer) OverallSummary() (*models.OverallSummary, error) {
	monitors, err := a.ds.GetMonitors()
	if err != nil {
		return nil, err
	}

	total, up, down, err := a.ds.GetHeartbeatCounts()
	if err != nil {
		return nil, err
	}

	from, to, err := a.ds.GetTimeRange()
	if err != nil {
		return nil, err
	}

	allTags, err := a.ds.GetAllMonitorTags()
	if err != nil {
		return nil, err
	}
	tagsByMonitor := map[int][]string{}
	tagCounts := map[string]int{}
	for _, mt := range allTags {
		tagsByMonitor[mt.MonitorID] = append(tagsByMonitor[mt.MonitorID], mt.TagName)
		tagCounts[mt.TagName]++
	}

	allDailyStats, err := a.ds.GetAllDailyStats()
	if err != nil {
		return nil, err
	}
	statsByMonitor := map[int][]models.StatRecord{}
	for _, st := range allDailyStats {
		statsByMonitor[st.MonitorID] = append(statsByMonitor[st.MonitorID], st)
	}

	activeCount := 0
	for _, m := range monitors {
		if m.Active {
			activeCount++
		}
	}

	var uptimePct float64
	if total > 0 {
		uptimePct = float64(up) / float64(up+down) * 100
	}

	summary := &models.OverallSummary{
		TotalMonitors:   len(monitors),
		ActiveMonitors:  activeCount,
		TotalHeartbeats: total,
		DataFrom:        from,
		DataTo:          to,
		OverallUptime:   uptimePct,
		TagCounts:       tagCounts,
	}

	totalIncidents := 0
	for _, m := range monitors {
		stats := statsByMonitor[m.ID]
		var pingSum float64
		var pingCount int
		ms := models.MonitorSummary{
			Monitor: m,
			Tags:    tagsByMonitor[m.ID],
		}

		for _, st := range stats {
			ms.UpCount += st.Up
			ms.DownCount += st.Down
			if st.Ping > 0 {
				pingSum += st.Ping * float64(st.Up+st.Down)
				pingCount += st.Up + st.Down
			}
		}
		if ms.UpCount+ms.DownCount > 0 {
			ms.UptimePct = float64(ms.UpCount) / float64(ms.UpCount+ms.DownCount) * 100
		}
		if pingCount > 0 {
			ms.AvgPing = pingSum / float64(pingCount)
		}
		ms.UptimeHours = float64(ms.UpCount) * float64(m.Interval) / 3600
		ms.DowntimeHours = float64(ms.DownCount) * float64(m.Interval) / 3600

		hbs, herr := a.ds.GetAllHeartbeats(m.ID)
		if herr == nil {
			incidents := detectIncidents(hbs, m.ID, m.Name)
			ms.IncidentCount = len(incidents)
			totalIncidents += ms.IncidentCount
		}

		summary.MonitorSummaries = append(summary.MonitorSummaries, ms)
	}
	summary.TotalIncidents = totalIncidents

	return summary, nil
}

func (a *Analyzer) TagSummaries() ([]models.TagSummary, error) {
	monitors, err := a.ds.GetMonitors()
	if err != nil {
		return nil, err
	}
	monitorMap := map[int]models.Monitor{}
	for _, m := range monitors {
		monitorMap[m.ID] = m
	}

	allTags, err := a.ds.GetAllMonitorTags()
	if err != nil {
		return nil, err
	}
	tagMonitors := map[string][]int{}
	tagMonitorNames := map[string][]string{}
	for _, mt := range allTags {
		tagMonitors[mt.TagName] = append(tagMonitors[mt.TagName], mt.MonitorID)
		if m, ok := monitorMap[mt.MonitorID]; ok {
			tagMonitorNames[mt.TagName] = append(tagMonitorNames[mt.TagName], m.Name)
		}
	}

	allDailyStats, err := a.ds.GetAllDailyStats()
	if err != nil {
		return nil, err
	}
	statsByMonitor := map[int][]models.StatRecord{}
	for _, st := range allDailyStats {
		statsByMonitor[st.MonitorID] = append(statsByMonitor[st.MonitorID], st)
	}

	var summaries []models.TagSummary
	for tagName, monitorIDs := range tagMonitors {
		ts := models.TagSummary{
			Name:         tagName,
			MonitorCount: len(monitorIDs),
			MonitorNames: tagMonitorNames[tagName],
		}

		var totalPingWeighted float64
		var totalPingChecks int
		var totalIncidents int

		for _, mid := range monitorIDs {
			m := monitorMap[mid]
			stats := statsByMonitor[mid]
			var mUp, mDown int
			for _, st := range stats {
				mUp += st.Up
				mDown += st.Down
				if st.Ping > 0 {
					totalPingWeighted += st.Ping * float64(st.Up+st.Down)
					totalPingChecks += st.Up + st.Down
				}
			}
			ts.TotalUp += mUp
			ts.TotalDown += mDown
			ts.UptimeHours += float64(mUp) * float64(m.Interval) / 3600
			ts.DowntimeHours += float64(mDown) * float64(m.Interval) / 3600

			hbs, herr := a.ds.GetAllHeartbeats(mid)
			if herr == nil {
				totalIncidents += len(detectIncidents(hbs, mid, m.Name))
			}
		}

		if ts.TotalUp+ts.TotalDown > 0 {
			ts.UptimePct = float64(ts.TotalUp) / float64(ts.TotalUp+ts.TotalDown) * 100
		}
		if totalPingChecks > 0 {
			ts.AvgPing = totalPingWeighted / float64(totalPingChecks)
		}
		ts.IncidentCount = totalIncidents

		summaries = append(summaries, ts)
	}

	sort.Slice(summaries, func(i, j int) bool {
		return summaries[i].Name < summaries[j].Name
	})
	return summaries, nil
}

func (a *Analyzer) MonitorDetail(monitorID int) (*models.MonitorSummary, error) {
	m, err := a.ds.GetMonitorByID(monitorID)
	if err != nil {
		return nil, err
	}

	hbs, err := a.ds.GetAllHeartbeats(monitorID)
	if err != nil {
		return nil, err
	}

	tags, err := a.ds.GetMonitorTags(monitorID)
	if err != nil {
		return nil, err
	}

	dailyStats, err := a.ds.GetDailyStats(monitorID)
	if err != nil {
		return nil, err
	}

	var tagNames []string
	for _, t := range tags {
		tagNames = append(tagNames, t.TagName)
	}

	summary := &models.MonitorSummary{
		Monitor:     m,
		Tags:        tagNames,
		TotalChecks: len(hbs),
	}

	if len(hbs) > 0 {
		summary.FirstSeen = hbs[0].Time
		summary.LastSeen = hbs[len(hbs)-1].Time
		summary.CurrentStatus = hbs[len(hbs)-1].Status
	}

	for _, st := range dailyStats {
		summary.UpCount += st.Up
		summary.DownCount += st.Down
	}
	if summary.UpCount+summary.DownCount > 0 {
		summary.UptimePct = float64(summary.UpCount) / float64(summary.UpCount+summary.DownCount) * 100
	}
	summary.TotalChecks = summary.UpCount + summary.DownCount
	summary.UptimeHours = float64(summary.UpCount) * float64(m.Interval) / 3600
	summary.DowntimeHours = float64(summary.DownCount) * float64(m.Interval) / 3600

	if len(hbs) == 0 {
		return summary, nil
	}

	var pings []float64
	for _, h := range hbs {
		if h.Ping > 0 {
			pings = append(pings, float64(h.Ping))
		}
	}

	if len(pings) > 0 {
		sort.Float64s(pings)
		var sum float64
		for _, p := range pings {
			sum += p
		}
		summary.AvgPing = sum / float64(len(pings))
		summary.MinPing = pings[0]
		summary.MaxPing = pings[len(pings)-1]
		p95Idx := int(math.Ceil(0.95*float64(len(pings)))) - 1
		if p95Idx < 0 {
			p95Idx = 0
		}
		summary.P95Ping = pings[p95Idx]
	}

	summary.Incidents = detectIncidents(hbs, monitorID, m.Name)
	summary.IncidentCount = len(summary.Incidents)

	return summary, nil
}

func detectIncidents(hbs []models.Heartbeat, monitorID int, monitorName string) []models.Incident {
	var incidents []models.Incident
	var current *models.Incident

	for _, h := range hbs {
		if h.Status == 2 { // down
			if current == nil {
				current = &models.Incident{
					MonitorID:   monitorID,
					MonitorName: monitorName,
					StartTime:   h.Time,
					Message:     h.Msg,
				}
			}
		} else if current != nil {
			current.EndTime = h.Time
			current.Duration = current.EndTime.Sub(current.StartTime)
			incidents = append(incidents, *current)
			current = nil
		}
	}

	if current != nil {
		current.EndTime = hbs[len(hbs)-1].Time
		current.Duration = current.EndTime.Sub(current.StartTime)
		incidents = append(incidents, *current)
	}

	return incidents
}

func (a *Analyzer) UptimeReport(period string) (string, error) {
	monitors, err := a.ds.GetMonitors()
	if err != nil {
		return "", err
	}

	_, to, err := a.ds.GetTimeRange()
	if err != nil {
		return "", err
	}

	var since int64
	var fromLabel string
	switch period {
	case "24h":
		since = to.Add(-24 * time.Hour).Unix()
		fromLabel = to.Add(-24 * time.Hour).Format("2006-01-02")
	case "7d":
		since = to.Add(-7 * 24 * time.Hour).Unix()
		fromLabel = to.Add(-7 * 24 * time.Hour).Format("2006-01-02")
	case "30d":
		since = to.Add(-30 * 24 * time.Hour).Unix()
		fromLabel = to.Add(-30 * 24 * time.Hour).Format("2006-01-02")
	case "90d":
		since = to.Add(-90 * 24 * time.Hour).Unix()
		fromLabel = to.Add(-90 * 24 * time.Hour).Format("2006-01-02")
	default:
		since = 0
		fromLabel = "all time"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Uptime Report (%s)\n", period))
	sb.WriteString(fmt.Sprintf("Period: %s to %s\n", fromLabel, to.Format("2006-01-02")))
	sb.WriteString(strings.Repeat("─", 100) + "\n")
	sb.WriteString(fmt.Sprintf("%-4s %-25s %10s %10s %10s %10s %10s\n",
		"ID", "Name", "Uptime %", "Up (hrs)", "Down (hrs)", "Avg Ping", "Incidents"))
	sb.WriteString(strings.Repeat("─", 100) + "\n")

	for _, m := range monitors {
		var stats []models.StatRecord
		if since == 0 {
			stats, err = a.ds.GetDailyStats(m.ID)
		} else {
			stats, err = a.ds.GetDailyStatsSince(m.ID, since)
		}
		if err != nil {
			return "", err
		}

		var totalUp, totalDown int
		var pingSum float64
		var pingCount int
		for _, st := range stats {
			totalUp += st.Up
			totalDown += st.Down
			if st.Ping > 0 {
				pingSum += st.Ping * float64(st.Up+st.Down)
				pingCount += st.Up + st.Down
			}
		}

		var uptimePct float64
		if totalUp+totalDown > 0 {
			uptimePct = float64(totalUp) / float64(totalUp+totalDown) * 100
		}
		var avgPing float64
		if pingCount > 0 {
			avgPing = pingSum / float64(pingCount)
		}

		uptimeHours := float64(totalUp) * float64(m.Interval) / 3600
		downtimeHours := float64(totalDown) * float64(m.Interval) / 3600

		// Count incidents
		hbs, herr := a.ds.GetAllHeartbeats(m.ID)
		var incidentCount int
		if herr == nil {
			// Filter heartbeats to period if needed
			if since > 0 {
				sinceTime := time.Unix(since, 0)
				var filtered []models.Heartbeat
				for _, h := range hbs {
					if !h.Time.Before(sinceTime) {
						filtered = append(filtered, h)
					}
				}
				hbs = filtered
			}
			incidentCount = len(detectIncidents(hbs, m.ID, m.Name))
		}

		name := m.Name
		if len(name) > 25 {
			name = name[:22] + "..."
		}

		sb.WriteString(fmt.Sprintf("%-4d %-25s %9.2f%% %10.1f %10.1f %8.0f ms %10d\n",
			m.ID, name, uptimePct, uptimeHours, downtimeHours, avgPing, incidentCount))
	}

	return sb.String(), nil
}

func (a *Analyzer) IncidentReport(monitorID int) ([]models.Incident, error) {
	monitors, err := a.ds.GetMonitors()
	if err != nil {
		return nil, err
	}
	monitorNames := map[int]string{}
	for _, m := range monitors {
		monitorNames[m.ID] = m.Name
	}

	if monitorID > 0 {
		hbs, err := a.ds.GetAllHeartbeats(monitorID)
		if err != nil {
			return nil, err
		}
		return detectIncidents(hbs, monitorID, monitorNames[monitorID]), nil
	}

	// All monitors
	var all []models.Incident
	for _, m := range monitors {
		hbs, err := a.ds.GetAllHeartbeats(m.ID)
		if err != nil {
			return nil, err
		}
		all = append(all, detectIncidents(hbs, m.ID, m.Name)...)
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].StartTime.After(all[j].StartTime)
	})
	return all, nil
}

func (a *Analyzer) ResponseTimeAnalysis(monitorID int) (string, error) {
	stats, err := a.ds.GetDailyStats(monitorID)
	if err != nil {
		return "", err
	}

	m, err := a.ds.GetMonitorByID(monitorID)
	if err != nil {
		return "", err
	}

	return formatResponseTimeTable(fmt.Sprintf("%s (#%d)", m.Name, m.ID), stats), nil
}

func (a *Analyzer) ResponseTimeAnalysisAll() (string, error) {
	monitors, err := a.ds.GetMonitors()
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	for i, m := range monitors {
		stats, err := a.ds.GetDailyStats(m.ID)
		if err != nil {
			return "", err
		}
		sb.WriteString(formatResponseTimeTable(fmt.Sprintf("%s (#%d)", m.Name, m.ID), stats))
		if i < len(monitors)-1 {
			sb.WriteString("\n")
		}
	}
	return sb.String(), nil
}

func formatResponseTimeTable(title string, stats []models.StatRecord) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Response Time Analysis: %s\n", title))
	sb.WriteString(strings.Repeat("─", 75) + "\n")
	sb.WriteString(fmt.Sprintf("%-12s %10s %10s %10s %8s %8s %10s\n", "Date", "Avg (ms)", "Min (ms)", "Max (ms)", "Up", "Down", "Uptime %"))
	sb.WriteString(strings.Repeat("─", 75) + "\n")

	var totalUp, totalDown int
	var pingWeightedSum float64
	var pingChecks int
	var globalMin, globalMax float64
	first := true

	for _, st := range stats {
		t := time.Unix(st.Timestamp, 0).UTC()
		var uptimePct float64
		if st.Up+st.Down > 0 {
			uptimePct = float64(st.Up) / float64(st.Up+st.Down) * 100
		}
		sb.WriteString(fmt.Sprintf("%-12s %10.0f %10.0f %10.0f %8d %8d %9.2f%%\n",
			t.Format("2006-01-02"), st.Ping, st.PingMin, st.PingMax, st.Up, st.Down, uptimePct))

		totalUp += st.Up
		totalDown += st.Down
		if st.Ping > 0 {
			pingWeightedSum += st.Ping * float64(st.Up+st.Down)
			pingChecks += st.Up + st.Down
		}
		if st.PingMin > 0 && (first || st.PingMin < globalMin) {
			globalMin = st.PingMin
		}
		if first || st.PingMax > globalMax {
			globalMax = st.PingMax
		}
		first = false
	}

	sb.WriteString(strings.Repeat("─", 75) + "\n")
	var totalAvgPing float64
	if pingChecks > 0 {
		totalAvgPing = pingWeightedSum / float64(pingChecks)
	}
	var totalUptimePct float64
	if totalUp+totalDown > 0 {
		totalUptimePct = float64(totalUp) / float64(totalUp+totalDown) * 100
	}
	sb.WriteString(fmt.Sprintf("%-12s %10.0f %10.0f %10.0f %8d %8d %9.2f%%\n",
		"TOTAL", totalAvgPing, globalMin, globalMax, totalUp, totalDown, totalUptimePct))

	return sb.String()
}
