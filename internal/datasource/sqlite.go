package datasource

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/Amin-MAG/uptime-kuma-analyzer/internal/models"

	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
)

type SQLiteSource struct {
	db *sql.DB
}

func NewSQLiteSource(path string) (*SQLiteSource, error) {
	db, err := sql.Open("sqlite3", "file:"+path+"?mode=ro")
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("connecting to database: %w", err)
	}
	return &SQLiteSource{db: db}, nil
}

func (s *SQLiteSource) Close() error {
	return s.db.Close()
}

func (s *SQLiteSource) GetMonitors() ([]models.Monitor, error) {
	rows, err := s.db.Query(`SELECT id, COALESCE(name,''), COALESCE(type,''), COALESCE(url,''), active, interval FROM monitor ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var monitors []models.Monitor
	for rows.Next() {
		var m models.Monitor
		if err := rows.Scan(&m.ID, &m.Name, &m.Type, &m.URL, &m.Active, &m.Interval); err != nil {
			return nil, err
		}
		monitors = append(monitors, m)
	}
	return monitors, rows.Err()
}

func (s *SQLiteSource) GetMonitorByID(id int) (models.Monitor, error) {
	var m models.Monitor
	err := s.db.QueryRow(`SELECT id, COALESCE(name,''), COALESCE(type,''), COALESCE(url,''), active, interval FROM monitor WHERE id = ?`, id).
		Scan(&m.ID, &m.Name, &m.Type, &m.URL, &m.Active, &m.Interval)
	if err != nil {
		return m, fmt.Errorf("monitor %d not found: %w", id, err)
	}
	return m, nil
}

func (s *SQLiteSource) GetAllHeartbeats(monitorID int) ([]models.Heartbeat, error) {
	rows, err := s.db.Query(`SELECT id, monitor_id, status, COALESCE(msg,''), time, COALESCE(ping,0), duration, important FROM heartbeat WHERE monitor_id = ? ORDER BY time`, monitorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hbs []models.Heartbeat
	for rows.Next() {
		var h models.Heartbeat
		var ts string
		if err := rows.Scan(&h.ID, &h.MonitorID, &h.Status, &h.Msg, &ts, &h.Ping, &h.Duration, &h.Important); err != nil {
			return nil, err
		}
		h.Time, _ = time.Parse(time.RFC3339Nano, ts)
		hbs = append(hbs, h)
	}
	return hbs, rows.Err()
}

func (s *SQLiteSource) GetHeartbeats(monitorID int, from, to time.Time) ([]models.Heartbeat, error) {
	rows, err := s.db.Query(`SELECT id, monitor_id, status, COALESCE(msg,''), time, COALESCE(ping,0), duration, important FROM heartbeat WHERE monitor_id = ? AND time >= ? AND time <= ? ORDER BY time`,
		monitorID, from.Format(time.RFC3339Nano), to.Format(time.RFC3339Nano))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hbs []models.Heartbeat
	for rows.Next() {
		var h models.Heartbeat
		var ts string
		if err := rows.Scan(&h.ID, &h.MonitorID, &h.Status, &h.Msg, &ts, &h.Ping, &h.Duration, &h.Important); err != nil {
			return nil, err
		}
		h.Time, _ = time.Parse(time.RFC3339Nano, ts)
		hbs = append(hbs, h)
	}
	return hbs, rows.Err()
}

func (s *SQLiteSource) GetDailyStats(monitorID int) ([]models.StatRecord, error) {
	return s.getStats("stat_daily", monitorID)
}

func (s *SQLiteSource) GetHourlyStats(monitorID int) ([]models.StatRecord, error) {
	return s.getStats("stat_hourly", monitorID)
}

func (s *SQLiteSource) getStats(table string, monitorID int) ([]models.StatRecord, error) {
	query := fmt.Sprintf(`SELECT id, monitor_id, timestamp, ping, ping_min, ping_max, up, down FROM %s WHERE monitor_id = ? ORDER BY timestamp`, table)
	rows, err := s.db.Query(query, monitorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.StatRecord
	for rows.Next() {
		var st models.StatRecord
		if err := rows.Scan(&st.ID, &st.MonitorID, &st.Timestamp, &st.Ping, &st.PingMin, &st.PingMax, &st.Up, &st.Down); err != nil {
			return nil, err
		}
		stats = append(stats, st)
	}
	return stats, rows.Err()
}

func (s *SQLiteSource) GetTags() ([]models.Tag, error) {
	rows, err := s.db.Query(`SELECT id, name, color FROM tag ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []models.Tag
	for rows.Next() {
		var t models.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Color); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

func (s *SQLiteSource) GetMonitorTags(monitorID int) ([]models.MonitorTag, error) {
	rows, err := s.db.Query(`SELECT mt.monitor_id, mt.tag_id, t.name, COALESCE(mt.value,'') FROM monitor_tag mt JOIN tag t ON mt.tag_id = t.id WHERE mt.monitor_id = ?`, monitorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []models.MonitorTag
	for rows.Next() {
		var mt models.MonitorTag
		if err := rows.Scan(&mt.MonitorID, &mt.TagID, &mt.TagName, &mt.Value); err != nil {
			return nil, err
		}
		tags = append(tags, mt)
	}
	return tags, rows.Err()
}

func (s *SQLiteSource) GetAllMonitorTags() ([]models.MonitorTag, error) {
	rows, err := s.db.Query(`SELECT mt.monitor_id, mt.tag_id, t.name, COALESCE(mt.value,'') FROM monitor_tag mt JOIN tag t ON mt.tag_id = t.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []models.MonitorTag
	for rows.Next() {
		var mt models.MonitorTag
		if err := rows.Scan(&mt.MonitorID, &mt.TagID, &mt.TagName, &mt.Value); err != nil {
			return nil, err
		}
		tags = append(tags, mt)
	}
	return tags, rows.Err()
}

func (s *SQLiteSource) GetHeartbeatCounts() (total, up, down int, err error) {
	err = s.db.QueryRow(`SELECT COUNT(*), SUM(CASE WHEN status=1 THEN 1 ELSE 0 END), SUM(CASE WHEN status=2 THEN 1 ELSE 0 END) FROM heartbeat`).
		Scan(&total, &up, &down)
	return
}

func (s *SQLiteSource) GetHeartbeatCountsByMonitor(monitorID int) (up, down int, err error) {
	err = s.db.QueryRow(`SELECT SUM(CASE WHEN status=1 THEN 1 ELSE 0 END), SUM(CASE WHEN status=2 THEN 1 ELSE 0 END) FROM heartbeat WHERE monitor_id = ?`, monitorID).
		Scan(&up, &down)
	return
}

func (s *SQLiteSource) GetTimeRange() (from, to time.Time, err error) {
	var fromStr, toStr string
	err = s.db.QueryRow(`SELECT MIN(time), MAX(time) FROM heartbeat`).Scan(&fromStr, &toStr)
	if err != nil {
		return
	}
	from = parseTime(fromStr)
	to = parseTime(toStr)
	return
}

func parseTime(s string) time.Time {
	for _, layout := range []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05.999",
		"2006-01-02 15:04:05",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

func (s *SQLiteSource) GetAllDailyStats() ([]models.StatRecord, error) {
	rows, err := s.db.Query(`SELECT id, monitor_id, timestamp, ping, ping_min, ping_max, up, down FROM stat_daily ORDER BY monitor_id, timestamp`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.StatRecord
	for rows.Next() {
		var st models.StatRecord
		if err := rows.Scan(&st.ID, &st.MonitorID, &st.Timestamp, &st.Ping, &st.PingMin, &st.PingMax, &st.Up, &st.Down); err != nil {
			return nil, err
		}
		stats = append(stats, st)
	}
	return stats, rows.Err()
}

func (s *SQLiteSource) GetDailyStatsSince(monitorID int, since int64) ([]models.StatRecord, error) {
	rows, err := s.db.Query(`SELECT id, monitor_id, timestamp, ping, ping_min, ping_max, up, down FROM stat_daily WHERE monitor_id = ? AND timestamp >= ? ORDER BY timestamp`, monitorID, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.StatRecord
	for rows.Next() {
		var st models.StatRecord
		if err := rows.Scan(&st.ID, &st.MonitorID, &st.Timestamp, &st.Ping, &st.PingMin, &st.PingMax, &st.Up, &st.Down); err != nil {
			return nil, err
		}
		stats = append(stats, st)
	}
	return stats, rows.Err()
}

func (s *SQLiteSource) GetAllDailyStatsSince(since int64) ([]models.StatRecord, error) {
	rows, err := s.db.Query(`SELECT id, monitor_id, timestamp, ping, ping_min, ping_max, up, down FROM stat_daily WHERE timestamp >= ? ORDER BY monitor_id, timestamp`, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.StatRecord
	for rows.Next() {
		var st models.StatRecord
		if err := rows.Scan(&st.ID, &st.MonitorID, &st.Timestamp, &st.Ping, &st.PingMin, &st.PingMax, &st.Up, &st.Down); err != nil {
			return nil, err
		}
		stats = append(stats, st)
	}
	return stats, rows.Err()
}
