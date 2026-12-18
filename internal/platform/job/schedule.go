package job

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

type Schedule struct {
	ID string
	Name string
	Queue string
	Payload Payload
	Priority int
	Attempts int
	Timeout time.Duration
	Interval time.Duration
	NextRunAt time.Time
}

func (s *Store) AddSchedule(ctx context.Context,schedule Schedule) error {
	if schedule.ID=="" || schedule.Name=="" { return fmt.Errorf("schedule id and handler name are required") }
	if schedule.Interval<time.Second { return fmt.Errorf("schedule interval must be at least one second") }
	if schedule.Queue=="" { schedule.Queue="default" }
	if schedule.Attempts<1 { schedule.Attempts=5 }
	if schedule.Timeout<=0 { schedule.Timeout=5*time.Minute }
	if schedule.NextRunAt.IsZero() { schedule.NextRunAt=time.Now().UTC().Add(schedule.Interval) }
	payload,err:=encode(schedule.Payload)
	if err!=nil { return fmt.Errorf("encode schedule payload: %w",err) }
	now:=time.Now().UTC()
	_,err=s.db.ExecContext(ctx,s.bind(`INSERT INTO nodra_job_schedules
		(id,name,queue,payload,priority,max_attempts,timeout_ms,interval_ms,next_run_at,enabled,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`),
		schedule.ID,schedule.Name,schedule.Queue,payload,schedule.Priority,schedule.Attempts,
		schedule.Timeout.Milliseconds(),schedule.Interval.Milliseconds(),schedule.NextRunAt,1,now,now)
	if err!=nil { return fmt.Errorf("create job schedule: %w",err) }
	return nil
}

func (s *Store) RemoveSchedule(ctx context.Context,id string) error {
	res,err:=s.db.ExecContext(ctx,s.bind(`UPDATE nodra_job_schedules SET enabled=0,updated_at=? WHERE id=? AND enabled=1`),time.Now().UTC(),id)
	if err!=nil { return fmt.Errorf("disable job schedule: %w",err) }
	n,_:=res.RowsAffected()
	if n==0 { return ErrNotFound }
	return nil
}

func (s *Store) DispatchDueSchedule(ctx context.Context) (bool,error) {
	tx,err:=s.db.BeginTx(ctx,nil)
	if err!=nil { return false,err }
	defer tx.Rollback()
	now:=time.Now().UTC()
	duePredicate := "next_run_at<=?"
	if s.dialect == "sqlite" {
		// SQLite stores TIMESTAMP values as text; compare parsed instants rather
		// than relying on the driver's differing timestamp string formats.
		duePredicate = "julianday(next_run_at)<=julianday(?)"
	}
	query:=`UPDATE nodra_job_schedules SET next_run_at=?,updated_at=?
		WHERE id=(SELECT id FROM nodra_job_schedules WHERE enabled=1 AND `+duePredicate+` ORDER BY next_run_at LIMIT 1)
		AND enabled=1 AND `+duePredicate+`
		RETURNING id,name,queue,payload,priority,max_attempts,timeout_ms,interval_ms`
	var schedule Schedule
	var payload string
	err=tx.QueryRowContext(ctx,s.bind(query),now,now,now,now).
		Scan(&schedule.ID,&schedule.Name,&schedule.Queue,&payload,&schedule.Priority,&schedule.Attempts,&schedule.Timeout,&schedule.Interval)
	if err==sql.ErrNoRows { return false,nil }
	if err!=nil { return false,fmt.Errorf("claim due job schedule: %w",err) }
	schedule.Timeout *= time.Millisecond
	schedule.Interval *= time.Millisecond
	if err:=json.Unmarshal([]byte(payload),&schedule.Payload); err!=nil { return false,fmt.Errorf("decode scheduled job payload: %w",err) }
	nextRun:=now.Add(schedule.Interval)
	if _,err:=tx.ExecContext(ctx,s.bind(`UPDATE nodra_job_schedules SET next_run_at=?,updated_at=? WHERE id=?`),nextRun,now,schedule.ID); err!=nil {
		return false,fmt.Errorf("advance job schedule: %w",err)
	}
	id,err:=randomID()
	if err!=nil { return false,err }
	_,err=tx.ExecContext(ctx,s.bind(`INSERT INTO nodra_jobs
		(id,name,queue,status,payload,priority,attempts,max_attempts,timeout_ms,run_at,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`),
		id,schedule.Name,schedule.Queue,string(StatusQueued),payload,schedule.Priority,0,
		schedule.Attempts,schedule.Timeout,now,now,now)
	if err!=nil { return false,fmt.Errorf("enqueue scheduled job: %w",err) }
	if err:=tx.Commit(); err!=nil { return false,fmt.Errorf("commit scheduled job: %w",err) }
	return true,nil
}
