package settings

import (
	"context"
	"database/sql"
	"fmt"
)

type Service struct{ db *sql.DB }

func NewService(db *sql.DB) *Service { return &Service{db: db} }

func (s *Service) Get(ctx context.Context) (map[string]string, error) {
	if s == nil || s.db == nil { return nil, fmt.Errorf("settings database is not configured") }
	rows, err := s.db.QueryContext(ctx, "SELECT key, value, secret FROM app_settings ORDER BY key")
	if err != nil { return nil, fmt.Errorf("read settings: %w", err) }
	defer rows.Close()
	values := make(map[string]string)
	for rows.Next() {
		var key, value string
		var secret bool
		if err := rows.Scan(&key, &value, &secret); err != nil { return nil, fmt.Errorf("scan setting: %w", err) }
		if !secret { values[key] = value }
	}
	if err := rows.Err(); err != nil { return nil, fmt.Errorf("iterate settings: %w", err) }
	return values, nil
}
