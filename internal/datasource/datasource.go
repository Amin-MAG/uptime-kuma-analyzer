package datasource

import (
	"time"

	"github.com/Amin-MAG/uptime-kuma-analyzer/internal/models"
)

// DataSource is the interface for fetching monitoring data.
// Currently implemented by SQLiteSource. Future implementations could
// support PostgreSQL or MariaDB backends.
type DataSource interface {
	GetMonitors() ([]models.Monitor, error)
	GetMonitorByID(id int) (models.Monitor, error)
	GetHeartbeats(monitorID int, from, to time.Time) ([]models.Heartbeat, error)
	GetAllHeartbeats(monitorID int) ([]models.Heartbeat, error)
	GetDailyStats(monitorID int) ([]models.StatRecord, error)
	GetHourlyStats(monitorID int) ([]models.StatRecord, error)
	GetTags() ([]models.Tag, error)
	GetMonitorTags(monitorID int) ([]models.MonitorTag, error)
	GetAllMonitorTags() ([]models.MonitorTag, error)
	GetHeartbeatCounts() (total, up, down int, err error)
	GetHeartbeatCountsByMonitor(monitorID int) (up, down int, err error)
	GetTimeRange() (from, to time.Time, err error)
	GetAllDailyStats() ([]models.StatRecord, error)
	GetDailyStatsSince(monitorID int, since int64) ([]models.StatRecord, error)
	GetAllDailyStatsSince(since int64) ([]models.StatRecord, error)
	Close() error
}
