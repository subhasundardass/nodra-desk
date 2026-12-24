package job

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Store struct {
	db      *sql.DB
	dialect string
}

func NewStore(db *sql.DB, dialect string) (*Store, error) {
	if db == nil {
		return nil, errors.New("job database is required")
	}
	if dialect != "sqlite" && dialect != "sqlite3" && dialect != "postgres" {
		return nil, fmt.Errorf("unsupported job database dialect %q", dialect)
	}
	if dialect == "sqlite3" {
		dialect = "sqlite"
	}
	return &Store{db: db, dialect: dialect}, nil
}

func (s *Store) bind(query string) string {
	if s.dialect != "postgres" {
		return query
	}
	var b strings.Builder
	n := 1
	for _, ch := range query {
		if ch == '?' {
			fmt.Fprintf(&b, "$%d", n)
			n++
		} else {
			b.WriteRune(ch)
		}
	}
	return b.String()
}

func (s *Store) Migrate(ctx context.Context) error {
	stamp := "TIMESTAMP"
	if s.dialect == "postgres" {
		stamp = "TIMESTAMPTZ"
	}
	statements := []string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS nodra_jobs (
			id TEXT PRIMARY KEY, name TEXT NOT NULL, queue TEXT NOT NULL,
			status TEXT NOT NULL, payload TEXT NOT NULL, result TEXT,
			last_error TEXT, priority INTEGER NOT NULL DEFAULT 0,
			attempts INTEGER NOT NULL DEFAULT 0, max_attempts INTEGER NOT NULL,
			timeout_ms BIGINT NOT NULL, run_at %s NOT NULL,
			lease_owner TEXT, lease_until %s, cancel_requested INTEGER NOT NULL DEFAULT 0,
			created_at %s NOT NULL, updated_at %s NOT NULL,
			started_at %s, finished_at %s
		)`, stamp, stamp, stamp, stamp, stamp, stamp),
		`CREATE INDEX IF NOT EXISTS nodra_jobs_claim_idx ON nodra_jobs (queue, status, run_at, priority)`,
		`CREATE INDEX IF NOT EXISTS nodra_jobs_lease_idx ON nodra_jobs (status, lease_until)`,
		`CREATE INDEX IF NOT EXISTS nodra_jobs_created_idx ON nodra_jobs (created_at)`,
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS nodra_job_schedules (
			id TEXT PRIMARY KEY, name TEXT NOT NULL, queue TEXT NOT NULL, payload TEXT NOT NULL,
			priority INTEGER NOT NULL DEFAULT 0, max_attempts INTEGER NOT NULL,
			timeout_ms BIGINT NOT NULL, interval_ms BIGINT NOT NULL,
			next_run_at %s NOT NULL, enabled INTEGER NOT NULL DEFAULT 1,
			created_at %s NOT NULL, updated_at %s NOT NULL
		)`, stamp, stamp, stamp),
		`CREATE INDEX IF NOT EXISTS nodra_job_schedules_due_idx ON nodra_job_schedules (enabled, next_run_at)`,
	}
	for _, statement := range statements {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("migrate background jobs: %w", err)
		}
	}
	return nil
}

func (s *Store) Enqueue(ctx context.Context, j Job) error {
	payload, err := encode(j.Payload)
	if err != nil {
		return fmt.Errorf("encode job payload: %w", err)
	}
	now := time.Now().UTC()
	if j.RunAt.IsZero() {
		j.RunAt = now
	}
	_, err = s.db.ExecContext(ctx, s.bind(`INSERT INTO nodra_jobs
		(id,name,queue,status,payload,priority,attempts,max_attempts,timeout_ms,run_at,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`),
		j.ID, j.Name, j.Queue, string(StatusQueued), payload, j.Priority, 0,
		j.MaxAttempts, j.Timeout.Milliseconds(), j.RunAt, now, now)
	if err != nil {
		return fmt.Errorf("enqueue job: %w", err)
	}
	return nil
}

func (s *Store) Claim(ctx context.Context, queue, leaseOwner string, lease time.Duration) (Job, bool, error) {
	now := time.Now().UTC()
	until := now.Add(lease)
	queueClause := ""
	args := []any{string(StatusRunning), leaseOwner, until, now, now}
	if queue != "" {
		queueClause = "queue=? AND "
		args = append(args, queue)
	}
	query := `UPDATE nodra_jobs
		SET status=?, attempts=attempts+1, lease_owner=?, lease_until=?, started_at=?, updated_at=?, cancel_requested=0
		WHERE id=(SELECT id FROM nodra_jobs
			WHERE ` + queueClause + `((status=? AND run_at<=?) OR (status=? AND lease_until<=?))
			ORDER BY priority DESC, run_at ASC, created_at ASC LIMIT 1)
		AND ((status=? AND run_at<=?) OR (status=? AND lease_until<=?))
		RETURNING id,name,queue,payload,priority,attempts,max_attempts,timeout_ms,run_at`
	args = append(args, string(StatusQueued), now, string(StatusRunning), now,
		string(StatusQueued), now, string(StatusRunning), now)
	var j Job
	var payload string
	err := s.db.QueryRowContext(ctx, s.bind(query), args...).Scan(
		&j.ID, &j.Name, &j.Queue, &payload, &j.Priority, &j.Attempts,
		&j.MaxAttempts, &j.Timeout, &j.RunAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, fmt.Errorf("claim job: %w", err)
	}
	j.Timeout *= time.Millisecond
	j.Status = StatusRunning
	if err := json.Unmarshal([]byte(payload), &j.Payload); err != nil {
		return Job{}, false, fmt.Errorf("decode claimed job payload: %w", err)
	}
	return j, true, nil
}

func (s *Store) RenewLease(ctx context.Context, id, owner string, lease time.Duration) (bool, bool, error) {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx, s.bind(`UPDATE nodra_jobs SET lease_until=?, updated_at=?
		WHERE id=? AND status=? AND lease_owner=? AND cancel_requested=0`),
		now.Add(lease), now, id, string(StatusRunning), owner)
	if err != nil {
		return false, false, fmt.Errorf("renew job lease: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, false, err
	}
	if n == 1 {
		return true, false, nil
	}
	var status string
	var cancel int
	err = s.db.QueryRowContext(ctx, s.bind(`SELECT status,cancel_requested FROM nodra_jobs WHERE id=? AND lease_owner=?`), id, owner).Scan(&status, &cancel)
	if errors.Is(err, sql.ErrNoRows) {
		return false, true, nil
	}
	if err != nil {
		return false, false, err
	}
	return false, cancel != 0 || status != string(StatusRunning), nil
}

func (s *Store) Complete(ctx context.Context, id, owner string, result Result) error {
	encoded, err := encode(result)
	if err != nil {
		return fmt.Errorf("encode job result: %w", err)
	}
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx, s.bind(`UPDATE nodra_jobs SET status=?,result=?,last_error=NULL,
		lease_owner=NULL,lease_until=NULL,updated_at=?,finished_at=?
		WHERE id=? AND status=? AND lease_owner=? AND cancel_requested=0`),
		string(StatusSucceeded), encoded, now, now, id, string(StatusRunning), owner)
	if err != nil {
		return fmt.Errorf("complete job: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		var status string
		checkErr := s.db.QueryRowContext(ctx, s.bind(`SELECT status FROM nodra_jobs WHERE id=?`), id).Scan(&status)
		if errors.Is(checkErr, sql.ErrNoRows) {
			return ErrNotFound
		}
		if checkErr != nil {
			return checkErr
		}
		if status == string(StatusCancelled) {
			return nil
		}
		return ErrNotFound
	}
	return nil
}

func (s *Store) Fail(ctx context.Context, id, owner, message string, retryDelay time.Duration) error {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx, s.bind(`UPDATE nodra_jobs SET
		status=CASE WHEN cancel_requested=1 THEN ? WHEN attempts < max_attempts THEN ? ELSE ? END,
		last_error=?, run_at=?, lease_owner=NULL,lease_until=NULL,updated_at=?,
		finished_at=CASE WHEN cancel_requested=1 OR attempts >= max_attempts THEN ? ELSE NULL END
		WHERE id=? AND status=? AND lease_owner=?`),
		string(StatusCancelled), string(StatusQueued), string(StatusFailed), message, now.Add(retryDelay), now, now,
		id, string(StatusRunning), owner)
	if err != nil {
		return fmt.Errorf("record job failure: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) Cancel(ctx context.Context, id string) error {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx, s.bind(`UPDATE nodra_jobs SET
		status=?,cancel_requested=CASE WHEN status=? THEN 1 ELSE cancel_requested END,
		updated_at=?,finished_at=?
		WHERE id=? AND status IN (?,?)`),
		string(StatusCancelled), string(StatusRunning), now, now, id,
		string(StatusQueued), string(StatusRunning))
	if err != nil {
		return fmt.Errorf("cancel job: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		var exists int
		if err := s.db.QueryRowContext(ctx, s.bind(`SELECT 1 FROM nodra_jobs WHERE id=?`), id).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) Get(ctx context.Context, id string) (Job, error) {
	var j Job
	var payload string
	var result, lastErr sql.NullString
	var started, finished sql.NullTime
	err := s.db.QueryRowContext(ctx, s.bind(`SELECT id,name,queue,status,payload,result,last_error,priority,attempts,max_attempts,timeout_ms,run_at,created_at,updated_at,started_at,finished_at FROM nodra_jobs WHERE id=?`), id).
		Scan(&j.ID, &j.Name, &j.Queue, &j.Status, &payload, &result, &lastErr, &j.Priority, &j.Attempts, &j.MaxAttempts, &j.Timeout, &j.RunAt, &j.CreatedAt, &j.UpdatedAt, &started, &finished)
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, ErrNotFound
	}
	if err != nil {
		return Job{}, fmt.Errorf("get job: %w", err)
	}
	j.Timeout *= time.Millisecond
	if err := json.Unmarshal([]byte(payload), &j.Payload); err != nil {
		return Job{}, err
	}
	if result.Valid {
		_ = json.Unmarshal([]byte(result.String), &j.Result)
	}
	if lastErr.Valid {
		j.LastError = lastErr.String
	}
	if started.Valid {
		j.StartedAt = &started.Time
	}
	if finished.Valid {
		j.FinishedAt = &finished.Time
	}
	return j, nil
}

func (s *Store) List(ctx context.Context, limit, offset int, status Status) ([]Job, error) {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	query := `SELECT id,name,queue,status,payload,result,last_error,priority,attempts,max_attempts,timeout_ms,run_at,created_at,updated_at,started_at,finished_at FROM nodra_jobs`
	args := []any{}
	if status != "" {
		query += ` WHERE status=?`
		args = append(args, string(status))
	}
	query += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := s.db.QueryContext(ctx, s.bind(query), args...)
	if err != nil {
		return nil, fmt.Errorf("list jobs: %w", err)
	}
	defer rows.Close()
	out := make([]Job, 0)
	for rows.Next() {
		var j Job
		var payload string
		var result, lastErr sql.NullString
		var started, finished sql.NullTime
		if err := rows.Scan(&j.ID, &j.Name, &j.Queue, &j.Status, &payload, &result, &lastErr, &j.Priority, &j.Attempts, &j.MaxAttempts, &j.Timeout, &j.RunAt, &j.CreatedAt, &j.UpdatedAt, &started, &finished); err != nil {
			return nil, fmt.Errorf("scan job: %w", err)
		}
		j.Timeout *= time.Millisecond
		if err := json.Unmarshal([]byte(payload), &j.Payload); err != nil {
			return nil, fmt.Errorf("decode job payload: %w", err)
		}
		if result.Valid {
			if err := json.Unmarshal([]byte(result.String), &j.Result); err != nil {
				return nil, fmt.Errorf("decode job result: %w", err)
			}
		}
		if lastErr.Valid {
			j.LastError = lastErr.String
		}
		if started.Valid {
			j.StartedAt = &started.Time
		}
		if finished.Valid {
			j.FinishedAt = &finished.Time
		}
		out = append(out, j)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate jobs: %w", err)
	}
	return out, nil
}
