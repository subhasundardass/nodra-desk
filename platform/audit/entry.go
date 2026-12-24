package audit

import "time"

// Entry represents a recorded application activity.
type Entry struct {
	ID        string         `json:"id"`
	Actor     string         `json:"actor"`
	Action    string         `json:"action"`
	Resource  string         `json:"resource"`
	Document  string         `json:"document"`
	Changes   map[string]any `json:"changes,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}


// ListResult is a bounded page of audit history.
type ListResult struct {
	Entries []Entry `json:"entries"`
	Total int `json:"total"`
	Limit int `json:"limit"`
	Offset int `json:"offset"`
}
