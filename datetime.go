package entitystore

import (
	"strings"
	"time"
)

// canonicalDateTimeLayout is the DATETIME literal format entitystore
// writes and expects back from the database.
const canonicalDateTimeLayout = "2006-01-02 15:04:05"

// datetimeColumnKeys are the row keys that hold DATETIME values.
var datetimeColumnKeys = []string{
	COLUMN_CREATED_AT,
	COLUMN_UPDATED_AT,
	COLUMN_DELETED_AT,
}

// normalizeDateTimeColumns rewrites driver-returned timestamp strings back
// to the canonical DATETIME format. With MySQL's parseTime=true, DATETIME
// columns scanned into string fields surface as RFC3339 ("...T...Z"),
// which strict-mode MySQL rejects on the next write (Error 1292
// "Incorrect datetime value"). Normalizing at hydration keeps every
// entity/attribute object's timestamps canonical so updates round-trip
// cleanly on every driver. Values already in canonical form — and empty
// strings — pass through untouched. The input map is never mutated: a copy
// is made lazily, only when a value actually needs rewriting, so the common
// already-canonical case allocates nothing.
func normalizeDateTimeColumns(data map[string]string) map[string]string {
	out := data
	copied := false
	for _, key := range datetimeColumnKeys {
		value, ok := data[key]
		if !ok || value == "" || !strings.Contains(value, "T") {
			continue
		}
		parsed, err := time.Parse(time.RFC3339Nano, value)
		if err != nil {
			continue
		}
		if !copied {
			out = make(map[string]string, len(data))
			for k, v := range data {
				out[k] = v
			}
			copied = true
		}
		out[key] = parsed.UTC().Format(canonicalDateTimeLayout)
	}
	return out
}
