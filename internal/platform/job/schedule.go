package job

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

type Schedule struct {
	ID        string
	Name      string
	Queue     string
	Payload   Payload
	Priority  int
	Attempts  int
	Timeout   time.Duration
	Interval  time.Duration
	NextRunAt time.Time
}

func (s *Store) AddSchedule(ctx context.Context, schedule Schedule) error {
	if schedule.ID == "" || schedule.Name == "" {
		return fmt.Errorf("schedule id and handler name are required")
	}
	if schedule.Interval < time.Second {
		return fmt.Errorf("schedule interval must be at least one second")
	}
	if schedule.Queue == "" {
		schedule.Queue = "default"
	}
	if schedule.Attempts < 1 {
		schedule.Attempts = 5
	}
	if schedule.Timeout <= 0 {
		schedule.Timeout = 5 * time.Minute
	}
	if schedule.NextRunAt.IsZero() {
		schedule.NextRunAt = time.Now().UTC().Add(schedule.Interval)
	}
	// SQLite drivers may preserve the input timezone when encoding TIMESTAMP values.
	// Normalize before persistence so scanned values compare consistently with UTC now.
	schedule.NextRunAt = schedule.NextRunAt.UTC()

	payload, err := encode(schedule.Payload)
	if err != nil {
		return fmt.Errorf("encode schedule payload: %w", err)
	}

	now := time.Now().UTC()
	_, err = s.db.ExecContext(ctx, s.bind(`INSERT INTO nodra_job_schedules
		(id,name,queue,payload,priority,max_attempts,timeout_ms,interval_ms,next_run_at,enabled,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`),
		schedule.ID, schedule.Name, schedule.Queue, payload, schedule.Priority, schedule.Attempts,
		schedule.Timeout.Milliseconds(), schedule.Interval.Milliseconds(), schedule.NextRunAt, 1, now, now)
	if err != nil {
		return fmt.Errorf("create job schedule: %w", err)
	}
	return nil
}

func (s *Store) RemoveSchedule(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, s.bind(`UPDATE nodra_job_schedules SET enabled=0,updated_at=? WHERE id=? AND enabled=1`), time.Now().UTC(), id)
	if err != nil {
		return fmt.Errorf("disable job schedule: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DispatchDueSchedule(ctx context.Context) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	now := time.Now().UTC()
	rows, err := tx.QueryContext(ctx, `SELECT id,name,queue,payload,priority,max_attempts,timeout_ms,interval_ms,next_run_at
		FROM nodra_job_schedules WHERE enabled=1`)
	if err != nil {
		return false, fmt.Errorf("list enabled job schedules: %w", err)
	}

	var due Schedule
	var duePayload string
	found := false
	for rows.Next() {
		var candidate Schedule
		var payload string
		if err := rows.Scan(
			&candidate.ID, &candidate.Name, &candidate.Queue, &payload,
			&candidate.Priority, &candidate.Attempts, &candidate.Timeout,
			&candidate.Interval, &candidate.NextRunAt,
		); err != nil {
			_ = rows.Close()
			return false, fmt.Errorf("scan job schedule: %w", err)
		}
		if candidate.NextRunAt.After(now) {
			continue
		}
		if !found || candidate.NextRunAt.Before(due.NextRunAt) {
			due = candidate
			duePayload = payload
			found = true
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return false, fmt.Errorf("iterate job schedules: %w", err)
	}
	if err := rows.Close(); err != nil {
		return false, fmt.Errorf("close job schedules: %w", err)
	}
	if !found {
		return false, nil
	}

	due.Timeout *= time.Millisecond
	due.Interval *= time.Millisecond
	if err := json.Unmarshal([]byte(duePayload), &due.Payload); err != nil {
		return false, fmt.Errorf("decode scheduled job payload: %w", err)
	}

	// Compare timestamps in Go. SQLite timestamp encodings vary by driver and
	// are not consistently understood by SQLite date functions. The original
	// timestamp is also used as a compare-and-swap guard so concurrent
	// schedulers cannot dispatch the same schedule twice.
	nextRun := now.Add(due.Interval)
	res, err := tx.ExecContext(ctx, s.bind(`UPDATE nodra_job_schedules
		SET next_run_at=?,updated_at=?
		WHERE id=? AND enabled=1 AND next_run_at=?`),
		nextRun, now, due.ID, due.NextRunAt)
	if err != nil {
		return false, fmt.Errorf("claim due job schedule: %w", err)
	}
	claimed, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("check claimed job schedule: %w", err)
	}
	if claimed == 0 {
		return false, nil
	}

	id, err := randomID()
	if err != nil {
		return false, err
	}
	_, err = tx.ExecContext(ctx, s.bind(`INSERT INTO nodra_jobs
		(id,name,queue,status,payload,priority,attempts,max_attempts,timeout_ms,run_at,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`),
		id, due.Name, due.Queue, string(StatusQueued), duePayload, due.Priority, 0,
		due.Attempts, due.Timeout.Milliseconds(), now, now, now)
	if err != nil {
		return false, fmt.Errorf("enqueue scheduled job: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit scheduled job: %w", err)
	}
	return true, nil
}

