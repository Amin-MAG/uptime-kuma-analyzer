package models

import "time"

type Monitor struct {
	ID       int
	Name     string
	Type     string
	URL      string
	Active   bool
	Interval int
}

type Heartbeat struct {
	ID        int
	MonitorID int
	Status    int // 0=pending, 1=up, 2=down, 3=maintenance
	Msg       string
	Time      time.Time
	Ping      int64
	Duration  int
	Important bool
}

type StatRecord struct {
	ID        int
	MonitorID int
	Timestamp int64
	Ping      float64
	PingMin   float64
	PingMax   float64
	Up        int
	Down      int
}

type Tag struct {
	ID    int
	Name  string
	Color string
}

type MonitorTag struct {
	MonitorID int
	TagID     int
	TagName   string
	Value     string
}

type MonitorSummary struct {
	Monitor       Monitor
	Tags          []string
	TotalChecks   int
	UpCount       int
	DownCount     int
	UptimePct     float64
	UptimeHours   float64
	DowntimeHours float64
	AvgPing       float64
	MinPing       float64
	MaxPing       float64
	P95Ping       float64
	FirstSeen     time.Time
	LastSeen      time.Time
	Incidents     []Incident
	IncidentCount int
	CurrentStatus int
}

type Incident struct {
	MonitorID   int
	MonitorName string
	StartTime   time.Time
	EndTime     time.Time
	Duration    time.Duration
	Message     string
}

type OverallSummary struct {
	TotalMonitors    int
	ActiveMonitors   int
	TotalHeartbeats  int
	TotalIncidents   int
	DataFrom         time.Time
	DataTo           time.Time
	OverallUptime    float64
	MonitorSummaries []MonitorSummary
	TagCounts        map[string]int
}

type TagSummary struct {
	Name           string
	MonitorCount   int
	MonitorNames   []string
	TotalUp        int
	TotalDown      int
	UptimePct      float64
	UptimeHours    float64
	DowntimeHours  float64
	AvgPing        float64
	IncidentCount  int
}
