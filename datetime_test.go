package entitystore

import "testing"

// TestNormalizeDateTimeColumns covers the MySQL parseTime round-trip: DATETIME
// columns scanned into string fields surface as RFC3339 and must be rewritten
// to the canonical "2006-01-02 15:04:05" layout before the next write, or
// strict-mode MySQL rejects the UPDATE with Error 1292.
func TestNormalizeDateTimeColumns(t *testing.T) {
	data := map[string]string{
		COLUMN_ID:         "abc",
		COLUMN_CREATED_AT: "2026-12-15T02:02:40Z",
		COLUMN_UPDATED_AT: "2026-12-15T02:02:41.123456789+02:00",
		COLUMN_DELETED_AT: "",
		"custom_key":      "2026-12-15T02:02:40Z", // not a datetime column — untouched
	}
	normalizeDateTimeColumns(data)

	if got := data[COLUMN_CREATED_AT]; got != "2026-12-15 02:02:40" {
		t.Errorf("created_at = %q, want canonical UTC", got)
	}
	// +02:00 offset is converted to UTC before formatting.
	if got := data[COLUMN_UPDATED_AT]; got != "2026-12-15 00:02:41" {
		t.Errorf("updated_at = %q, want canonical UTC", got)
	}
	if got := data[COLUMN_DELETED_AT]; got != "" {
		t.Errorf("deleted_at = %q, want empty", got)
	}
	if got := data["custom_key"]; got != "2026-12-15T02:02:40Z" {
		t.Errorf("custom_key = %q, want untouched", got)
	}
}

func TestNewEntityFromExistingData_NormalizesTimestamps(t *testing.T) {
	entity := NewEntityFromExistingData(map[string]string{
		COLUMN_ID:         "e1",
		COLUMN_CREATED_AT: "2026-12-15T02:02:40Z",
		COLUMN_UPDATED_AT: "2026-12-15 03:04:05",
	})
	if got := entity.GetCreatedAt(); got != "2026-12-15 02:02:40" {
		t.Errorf("GetCreatedAt = %q, want canonical", got)
	}
	if got := entity.GetUpdatedAt(); got != "2026-12-15 03:04:05" {
		t.Errorf("GetUpdatedAt = %q, want canonical passthrough", got)
	}
}

func TestNewAttributeFromExistingData_NormalizesTimestamps(t *testing.T) {
	attr := NewAttributeFromExistingData(map[string]string{
		COLUMN_ID:         "a1",
		COLUMN_CREATED_AT: "2026-12-15T02:02:40.5Z",
	})
	if got := attr.GetCreatedAt(); got != "2026-12-15 02:02:40" {
		t.Errorf("GetCreatedAt = %q, want canonical", got)
	}
}
