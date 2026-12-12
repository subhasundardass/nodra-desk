package settings

import (
	"context"
	"fmt"
	"github.com/incurl/nodra-desk/ent"
)

type Service struct{ db *ent.Client }

func NewService(db *ent.Client) *Service { return &Service{db: db} }
func (s *Service) Get(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.AppSetting.Query().All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read settings: %w", err)
	}
	values := make(map[string]string, len(rows))
	for _, v := range rows {
		if !v.Secret {
			values[v.Key] = v.Value
		}
	}
	return values, nil
}
