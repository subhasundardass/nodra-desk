package documents

import (
	"time"
)

// asTime converts timestamp values returned by SQLite and PostgreSQL drivers.
// SQLite commonly returns strings or byte slices, while PostgreSQL returns time.Time.
func asTime(value any) time.Time {
	switch typed := value.(type) {
	case time.Time:
		return typed
	case string:
		return parseDatabaseTime(typed)
	case []byte:
		return parseDatabaseTime(string(typed))
	default:
		return time.Time{}
	}
}

func parseDatabaseTime(value string) time.Time {
	if value == "" {
		return time.Time{}
	}

	layouts := []string{
		time.RFC3339Nano,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed
		}
	}
	return time.Time{}
}
