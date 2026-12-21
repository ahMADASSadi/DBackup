package repository

import (
	"context"
	"time"

	"dbackup/internal/model"
)

func (s *Store) InsertHealthCheck(ctx context.Context, item model.HealthCheck) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO health_checks(id, source_id, status, latency_ms, error_summary, trigger, checked_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.SourceID, item.Status, item.LatencyMS, item.ErrorSummary, item.Trigger, formatTime(item.CheckedAt))
	return err
}

func (s *Store) ListHealthChecks(ctx context.Context, filter model.HealthCheckFilter) (model.HealthCheckPage, error) {
	where := ` WHERE 1=1`
	args := []any{}
	if filter.SourceID != "" {
		where += ` AND health_checks.source_id = ?`
		args = append(args, filter.SourceID)
	}
	if filter.Status != "" {
		where += ` AND health_checks.status = ?`
		args = append(args, filter.Status)
	}
	var total int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM health_checks JOIN sources ON sources.id = health_checks.source_id`+where, args...).Scan(&total); err != nil {
		return model.HealthCheckPage{}, err
	}
	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}
	query := `SELECT health_checks.id, health_checks.source_id, sources.name, health_checks.status, health_checks.latency_ms,
		health_checks.error_summary, health_checks.trigger, health_checks.checked_at
		FROM health_checks JOIN sources ON sources.id = health_checks.source_id` + where +
		` ORDER BY health_checks.checked_at DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return model.HealthCheckPage{}, err
	}
	defer rows.Close()
	page := model.HealthCheckPage{Limit: limit, Offset: offset, Total: total, Items: []model.HealthCheck{}}
	for rows.Next() {
		item, err := scanHealthCheck(rows)
		if err != nil {
			return model.HealthCheckPage{}, err
		}
		page.Items = append(page.Items, item)
	}
	return page, rows.Err()
}

func (s *Store) PruneHealthChecks(ctx context.Context, sourceID string, before time.Time) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM health_checks WHERE source_id = ? AND checked_at < ?`, sourceID, formatTime(before))
	return err
}

func (s *Store) SummarizeHealthChecks(ctx context.Context, sourceID string, from, to time.Time) ([]model.HealthCheckDay, error) {
	where := ` WHERE checked_at >= ? AND checked_at < ?`
	args := []any{formatTime(from), formatTime(to)}
	if sourceID != "" {
		where += ` AND source_id = ?`
		args = append(args, sourceID)
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT substr(checked_at, 1, 10),
		SUM(CASE WHEN status = 'ok' THEN 1 ELSE 0 END),
		SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END)
		FROM health_checks`+where+` GROUP BY substr(checked_at, 1, 10) ORDER BY 1`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	days := []model.HealthCheckDay{}
	for rows.Next() {
		var day model.HealthCheckDay
		if err := rows.Scan(&day.Date, &day.OK, &day.Failed); err != nil {
			return nil, err
		}
		days = append(days, day)
	}
	return days, rows.Err()
}

func scanHealthCheck(row scanner) (model.HealthCheck, error) {
	var item model.HealthCheck
	var checked string
	err := row.Scan(&item.ID, &item.SourceID, &item.SourceName, &item.Status, &item.LatencyMS, &item.ErrorSummary, &item.Trigger, &checked)
	if err != nil {
		return model.HealthCheck{}, err
	}
	item.CheckedAt, err = parseTime(checked)
	if err != nil {
		return model.HealthCheck{}, err
	}
	return item, nil
}
