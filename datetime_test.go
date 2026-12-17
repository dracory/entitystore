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
	normalized := normalizeDateTimeColumns(data)

	if got := normalized[COLUMN_CREATED_AT]; got != "2026-12-15 02:02:40" {
		t.Errorf("created_at = %q, want canonical UTC", got)
	}
	// +02:00 offset is converted to UTC before formatting.
	if got := normalized[COLUMN_UPDATED_AT]; got != "2026-12-15 00:02:41" {
		t.Errorf("updated_at = %q, want canonical UTC", got)
	}
	if got := normalized[COLUMN_DELETED_AT]; got != "" {
		t.Errorf("deleted_at = %q, want empty", got)
	}
	if got := normalized["custom_key"]; got != "2026-12-15T02:02:40Z" {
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

// TestNormalizeDateTimeColumnsDoesNotMutateInput ensures the caller's map is
// never rewritten in place — constructors receive maps built from scan rows
// that callers may reuse, and hidden mutation is a side effect nobody expects
// from a hydration helper.
func TestNormalizeDateTimeColumnsDoesNotMutateInput(t *testing.T) {
	input := map[string]string{
		COLUMN_ID:         "e1",
		COLUMN_CREATED_AT: "2026-12-15T02:02:40Z",
	}
	_ = NewEntityFromExistingData(input)

	if got := input[COLUMN_CREATED_AT]; got != "2026-12-15T02:02:40Z" {
		t.Errorf("input map was mutated: created_at = %q, want original RFC3339 value", got)
	}
}
