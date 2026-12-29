package entitystore

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/dracory/neat/contracts/database/orm"
)

func TestStoreAttributeFind(t *testing.T) {
	db := InitDB("store_attr_find_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "attr_find_entity",
		AttributeTableName: "attr_find_attribute",
		AutomigrateEnabled: true,
	})

	if err != nil {
		t.Fatal(err)
	}

	for _, entityID := range []string{"entity1", "entity2", "entity3"} {
		errSet1 := store.AttributeSetString(context.Background(), entityID, "attr1", "val1")
		if errSet1 != nil {
			t.Fatal(errSet1)
		}
		errSet2 := store.AttributeSetString(context.Background(), entityID, "attr2", "val2")
		if errSet2 != nil {
			t.Fatal(errSet2)
		}
	}

	attr, errFind := store.AttributeFind(context.Background(), "entity2", "attr1")

	if errFind != nil {
		t.Fatal("AttributeFind failed:", errFind)
	}

	if attr == nil {
		t.Fatal("Attribute should be found")
	}

	if attr.GetValue() != "val1" {
		t.Fatal("Attribute value mismatch")
	}
}

func TestStoreAttributeList(t *testing.T) {
	db := InitDB("store_attr_list_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "attr_list_entity",
		AttributeTableName: "attr_list_attribute",
		AutomigrateEnabled: true,
	})

	if err != nil {
		t.Fatal(err)
	}

	entityID := "test-entity"
	err = store.AttributeSetString(context.Background(), entityID, "attr1", "val1")
	if err != nil {
		t.Fatal("AttributeSetString failed:", err)
	}
	err = store.AttributeSetString(context.Background(), entityID, "attr2", "val2")
	if err != nil {
		t.Fatal("AttributeSetString failed:", err)
	}

	list, err := store.AttributeList(context.Background(), AttributeQuery().WithEntityID(entityID))
	if err != nil {
		t.Fatal("AttributeList failed:", err)
	}

	if len(list) != 2 {
		t.Fatal("Expected 2 attributes, got:", len(list))
	}
}

func TestStoreAttributeGetString(t *testing.T) {
	db := InitDB("store_attr_get_str_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "attr_get_str_entity",
		AttributeTableName: "attr_get_str_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	entityID := "test-entity"

	// Test getting non-existent attribute
	value, exists, err := store.AttributeGetString(ctx, entityID, "missing")
	if err != nil {
		t.Fatal("AttributeGetString error for missing attr:", err)
	}
	if exists {
		t.Fatal("Expected exists=false for missing attribute")
	}
	if value != "" {
		t.Fatal("Expected empty value for missing attribute")
	}

	// Set and get
	err = store.AttributeSetString(ctx, entityID, "name", "John")
	if err != nil {
		t.Fatal("AttributeSetString failed:", err)
	}

	value, exists, err = store.AttributeGetString(ctx, entityID, "name")
	if err != nil {
		t.Fatal("AttributeGetString failed:", err)
	}
	if !exists {
		t.Fatal("Expected exists=true")
	}
	if value != "John" {
		t.Fatalf("Expected 'John', got '%s'", value)
	}
}

func TestStoreAttributeGetInt(t *testing.T) {
	db := InitDB("store_attr_get_int_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "attr_get_int_entity",
		AttributeTableName: "attr_get_int_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	entityID := "test-entity"

	// Test getting non-existent attribute
	value, exists, err := store.AttributeGetInt(ctx, entityID, "missing")
	if err != nil {
		t.Fatal("AttributeGetInt error for missing attr:", err)
	}
	if exists {
		t.Fatal("Expected exists=false for missing attribute")
	}
	if value != 0 {
		t.Fatal("Expected zero value for missing attribute")
	}

	// Set and get
	err = store.AttributeSetInt(ctx, entityID, "age", 42)
	if err != nil {
		t.Fatal("AttributeSetInt failed:", err)
	}

	value, exists, err = store.AttributeGetInt(ctx, entityID, "age")
	if err != nil {
		t.Fatal("AttributeGetInt failed:", err)
	}
	if !exists {
		t.Fatal("Expected exists=true")
	}
	if value != 42 {
		t.Fatalf("Expected 42, got %d", value)
	}

	// Test negative number
	err = store.AttributeSetInt(ctx, entityID, "negative", -100)
	if err != nil {
		t.Fatal("AttributeSetInt failed:", err)
	}

	value, exists, err = store.AttributeGetInt(ctx, entityID, "negative")
	if err != nil {
		t.Fatal("AttributeGetInt failed:", err)
	}
	if !exists {
		t.Fatal("Expected exists=true")
	}
	if value != -100 {
		t.Fatalf("Expected -100, got %d", value)
	}
}

func TestStoreAttributeGetFloat(t *testing.T) {
	db := InitDB("store_attr_get_float_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "attr_get_float_entity",
		AttributeTableName: "attr_get_float_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	entityID := "test-entity"

	// Test getting non-existent attribute
	value, exists, err := store.AttributeGetFloat(ctx, entityID, "missing")
	if err != nil {
		t.Fatal("AttributeGetFloat error for missing attr:", err)
	}
	if exists {
		t.Fatal("Expected exists=false for missing attribute")
	}
	if value != 0 {
		t.Fatal("Expected zero value for missing attribute")
	}

	// Set and get
	err = store.AttributeSetFloat(ctx, entityID, "price", 19.99)
	if err != nil {
		t.Fatal("AttributeSetFloat failed:", err)
	}

	value, exists, err = store.AttributeGetFloat(ctx, entityID, "price")
	if err != nil {
		t.Fatal("AttributeGetFloat failed:", err)
	}
	if !exists {
		t.Fatal("Expected exists=true")
	}
	if value != 19.99 {
		t.Fatalf("Expected 19.99, got %f", value)
	}

	// Test negative number
	err = store.AttributeSetFloat(ctx, entityID, "temperature", -273.15)
	if err != nil {
		t.Fatal("AttributeSetFloat failed:", err)
	}

	value, exists, err = store.AttributeGetFloat(ctx, entityID, "temperature")
	if err != nil {
		t.Fatal("AttributeGetFloat failed:", err)
	}
	if !exists {
		t.Fatal("Expected exists=true")
	}
	if value != -273.15 {
		t.Fatalf("Expected -273.15, got %f", value)
	}
}

// TestStoreAttributeListWithEntityTypeJoin tests the JOIN-based filtering
// by entity type (WP posts/postmeta pattern). Attributes from entities of
// the requested type should be returned; attributes from other entity types
// should be excluded.
func TestStoreAttributeListWithEntityTypeJoin(t *testing.T) {
	db := InitDB("store_attr_join_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "attr_join_entity",
		AttributeTableName: "attr_join_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	// Create entities of two types
	entity1, err := store.EntityCreateWithType(ctx, "page_view")
	if err != nil {
		t.Fatal("EntityCreateWithType failed:", err)
	}
	entity2, err := store.EntityCreateWithType(ctx, "page_view")
	if err != nil {
		t.Fatal("EntityCreateWithType failed:", err)
	}
	entity3, err := store.EntityCreateWithType(ctx, "order")
	if err != nil {
		t.Fatal("EntityCreateWithType failed:", err)
	}

	// Set utm_source on all three entities
	if err := store.AttributeSetString(ctx, entity1.GetID(), "utm_source", "reddit"); err != nil {
		t.Fatal("AttributeSetString failed:", err)
	}
	if err := store.AttributeSetString(ctx, entity2.GetID(), "utm_source", "linkedin"); err != nil {
		t.Fatal("AttributeSetString failed:", err)
	}
	if err := store.AttributeSetString(ctx, entity3.GetID(), "utm_source", "direct"); err != nil {
		t.Fatal("AttributeSetString failed:", err)
	}

	// Query: all utm_source attributes for page_view entities only
	list, err := store.AttributeList(ctx, AttributeQuery().
		WithEntityType("page_view").
		WithAttributeKey("utm_source").
		WithLimit(100))
	if err != nil {
		t.Fatal("AttributeList with EntityType join failed:", err)
	}

	if len(list) != 2 {
		t.Fatalf("Expected 2 attributes for page_view entities, got %d", len(list))
	}

	// Verify both page_view attributes are present (reddit + linkedin), order entity excluded
	values := map[string]bool{}
	for _, attr := range list {
		values[attr.GetValue()] = true
	}
	if !values["reddit"] {
		t.Error("Expected 'reddit' in results")
	}
	if !values["linkedin"] {
		t.Error("Expected 'linkedin' in results")
	}
	if values["direct"] {
		t.Error("'direct' (order entity) should be excluded by EntityType filter")
	}
}

// TestStoreAttributeFindByHandleWithJoin tests AttributeFindByHandle which
// relies on the EntityType + EntityHandle join path in AttributeList.
func TestStoreAttributeFindByHandleWithJoin(t *testing.T) {
	db := InitDB("store_attr_handle_join_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "attr_handle_join_entity",
		AttributeTableName: "attr_handle_join_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	// Create entity with handle
	entity, err := store.EntityCreateWithType(ctx, "product")
	if err != nil {
		t.Fatal("EntityCreateWithType failed:", err)
	}
	entity.SetHandle("my-product")
	if err := store.EntityUpdate(ctx, entity); err != nil {
		t.Fatal("EntityUpdate failed:", err)
	}

	// Set attribute
	if err := store.AttributeSetString(ctx, entity.GetID(), "price", "29.99"); err != nil {
		t.Fatal("AttributeSetString failed:", err)
	}

	// Find by handle — uses EntityType + EntityHandle join
	attr, err := store.AttributeFindByHandle(ctx, "product", "my-product", "price")
	if err != nil {
		t.Fatal("AttributeFindByHandle failed:", err)
	}
	if attr == nil {
		t.Fatal("Expected attribute to be found by handle")
	}
	if attr.GetValue() != "29.99" {
		t.Fatalf("Expected '29.99', got '%s'", attr.GetValue())
	}

	// Wrong handle should return nil
	attrWrong, err := store.AttributeFindByHandle(ctx, "product", "wrong-handle", "price")
	if err != nil {
		t.Fatal("AttributeFindByHandle failed:", err)
	}
	if attrWrong != nil {
		t.Error("Expected nil for wrong handle")
	}

	// Wrong type should return nil
	attrWrongType, err := store.AttributeFindByHandle(ctx, "order", "my-product", "price")
	if err != nil {
		t.Fatal("AttributeFindByHandle failed:", err)
	}
	if attrWrongType != nil {
		t.Error("Expected nil for wrong entity type")
	}
}

func TestStoreAttributesSetAtomicity(t *testing.T) {
	db := InitDB("attr_set_atomicity_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "atomic_entity",
		AttributeTableName: "atomic_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal("NewStore failed:", err)
	}

	ctx := context.Background()

	entity, err := store.EntityCreateWithType(ctx, "product")
	if err != nil {
		t.Fatal("EntityCreateWithType failed:", err)
	}

	// Call AttributesSet with one valid attribute and one with an empty key.
	// The empty key causes AttributeFind to return "attribute key cannot be empty".
	// Map iteration order is non-deterministic, so:
	// - If empty key is iterated first: error returns immediately, nothing committed.
	// - If valid key is iterated first: "color" commits, then empty key fails.
	//   In this case, "color" should be rolled back if the operation is atomic.
	//
	// We run the test with -count=10 to hit both orderings with high probability.
	// The test FAILS when the valid key commits first and is not rolled back.
	attrs := map[string]string{
		"color": "red",
		"":      "should-fail",
	}

	err = store.AttributesSet(ctx, entity.ID(), attrs)
	if err == nil {
		t.Fatal("Expected error from AttributesSet with empty key, got nil")
	}

	// If atomic, "color" should NOT exist after the error.
	// If not atomic, "color" may exist if it was iterated before the empty key.
	_, exists, err := store.AttributeGetString(ctx, entity.ID(), "color")
	if err != nil {
		t.Fatal("AttributeGetString failed:", err)
	}
	if exists {
		t.Fatal("Expected color attribute to NOT exist after AttributesSet failure. " +
			"Partial write detected — AttributesSet is not atomic: the valid attribute " +
			"was committed before the empty-key error and was not rolled back.")
	}
}

// TestStoreAttributeListByKeys tests the AttributeKeys filter —
// a single WHERE IN on attribute_key returning only the requested keys,
// combined with the EntityType join.
func TestStoreAttributeListByKeys(t *testing.T) {
	db := InitDB("store_attr_keys_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "attr_keys_entity",
		AttributeTableName: "attr_keys_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	entity, err := store.EntityCreateWithType(ctx, "character")
	if err != nil {
		t.Fatal("EntityCreateWithType failed:", err)
	}
	other, err := store.EntityCreateWithType(ctx, "order")
	if err != nil {
		t.Fatal("EntityCreateWithType failed:", err)
	}

	for k, v := range map[string]string{"name": "Ada", "title": "Countess", "system_prompt": "secret"} {
		if err := store.AttributeSetString(ctx, entity.ID(), k, v); err != nil {
			t.Fatal("AttributeSetString failed:", err)
		}
	}
	if err := store.AttributeSetString(ctx, other.ID(), "name", "NotAda"); err != nil {
		t.Fatal("AttributeSetString failed:", err)
	}

	// Only the two requested keys, only for the character entity type
	list, err := store.AttributeList(ctx, AttributeQuery().
		WithEntityType("character").
		WithAttributeKeys([]string{"name", "title"}))
	if err != nil {
		t.Fatal("AttributeList failed:", err)
	}
	if len(list) != 2 {
		t.Fatalf("Expected 2 attributes, got %d", len(list))
	}
	keys := map[string]string{}
	for _, a := range list {
		keys[a.GetKey()] = a.GetValue()
	}
	if keys["name"] != "Ada" {
		t.Errorf("Expected name=Ada, got %q", keys["name"])
	}
	if keys["title"] != "Countess" {
		t.Errorf("Expected title=Countess, got %q", keys["title"])
	}
	if _, ok := keys["system_prompt"]; ok {
		t.Error("system_prompt should be excluded by AttributeKeys filter")
	}

	// AttributeKeys also applies to AttributeCount (shared filter builder)
	count, err := store.AttributeCount(ctx, AttributeQuery().
		WithEntityType("character").
		WithAttributeKeys([]string{"name", "title"}))
	if err != nil {
		t.Fatal("AttributeCount failed:", err)
	}
	if count != 2 {
		t.Fatalf("Expected count 2, got %d", count)
	}
}

func TestStoreAttributeCount(t *testing.T) {
	db := InitDB("attr_count_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "count_entity",
		AttributeTableName: "count_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal("NewStore failed:", err)
	}

	ctx := context.Background()

	// Create 3 entities with attributes
	for i := 0; i < 3; i++ {
		entity, err := store.EntityCreateWithType(ctx, "product")
		if err != nil {
			t.Fatal("EntityCreateWithType failed:", err)
		}
		err = store.AttributeSetString(ctx, entity.ID(), "color", "red")
		if err != nil {
			t.Fatal("AttributeSetString failed:", err)
		}
		err = store.AttributeSetString(ctx, entity.ID(), "size", "large")
		if err != nil {
			t.Fatal("AttributeSetString failed:", err)
		}
	}

	// Count all attributes (6 total: 3 entities × 2 attrs)
	count, err := store.AttributeCount(ctx, AttributeQuery())
	if err != nil {
		t.Fatal("AttributeCount failed:", err)
	}
	if count != 6 {
		t.Fatalf("Expected count 6, got %d", count)
	}

	// Count by AttributeKey
	count, err = store.AttributeCount(ctx, AttributeQuery().WithAttributeKey("color"))
	if err != nil {
		t.Fatal("AttributeCount failed:", err)
	}
	if count != 3 {
		t.Fatalf("Expected count 3 for key=color, got %d", count)
	}

	// Count with JOIN path (EntityType filter)
	count, err = store.AttributeCount(ctx, AttributeQuery().WithEntityType("product"))
	if err != nil {
		t.Fatal("AttributeCount with JOIN failed:", err)
	}
	if count != 6 {
		t.Fatalf("Expected count 6 for EntityType=product, got %d", count)
	}

	// Verify count matches list length for the JOIN path
	list, err := store.AttributeList(ctx, AttributeQuery().WithEntityType("product"))
	if err != nil {
		t.Fatal("AttributeList failed:", err)
	}
	if int64(len(list)) != count {
		t.Fatalf("Count (%d) does not match list length (%d) for EntityType=product", count, len(list))
	}

	// Count by EntityID
	entity, err := store.EntityCreateWithType(ctx, "product")
	if err != nil {
		t.Fatal("EntityCreateWithType failed:", err)
	}
	err = store.AttributeSetString(ctx, entity.ID(), "weight", "100")
	if err != nil {
		t.Fatal("AttributeSetString failed:", err)
	}

	count, err = store.AttributeCount(ctx, AttributeQuery().WithEntityID(entity.ID()))
	if err != nil {
		t.Fatal("AttributeCount failed:", err)
	}
	if count != 1 {
		t.Fatalf("Expected count 1 for single entity, got %d", count)
	}
}

func TestStoreAttributesSetDuplicateKeyFallback(t *testing.T) {
	db := InitDB("attr_dup_fallback_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "dup_entity",
		AttributeTableName: "dup_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal("NewStore failed:", err)
	}

	ctx := context.Background()
	entity, err := store.EntityCreateWithType(ctx, "product")
	if err != nil {
		t.Fatal("EntityCreateWithType failed:", err)
	}

	// Seed an existing attribute so the (entity_id, attribute_key) unique index is populated.
	if err := store.AttributeSetString(ctx, entity.ID(), "color", "red"); err != nil {
		t.Fatal("initial AttributeSetString failed:", err)
	}

	// Force the insert branch inside a transaction: insert a fresh key, then hit the
	// unique constraint on "color" (which must roll back to the savepoint without
	// losing "size" and fall back to UPDATE), then insert a third key.
	impl := store.(*storeImplementation)
	now := "2026-10-18 12:00:00"
	err = impl.db.Transaction(func(tx orm.Query) error {
		if err := impl.attributeInsertWithFallback(tx, entity.ID(), "size", "large", now); err != nil {
			return err
		}
		if err := impl.attributeInsertWithFallback(tx, entity.ID(), "color", "blue", now); err != nil {
			return err
		}
		return impl.attributeInsertWithFallback(tx, entity.ID(), "weight", "200", now)
	})
	if err != nil {
		t.Fatalf("attributeInsertWithFallback transaction failed: %v", err)
	}

	for key, want := range map[string]string{"size": "large", "color": "blue", "weight": "200"} {
		got, exists, err := store.AttributeGetString(ctx, entity.ID(), key)
		if err != nil {
			t.Fatalf("AttributeGetString(%q) failed: %v", key, err)
		}
		if !exists || got != want {
			t.Fatalf("AttributeGetString(%q) = (%q, %v), want (%q, true)", key, got, exists, want)
		}
	}
}

// TestStoreAttributesSetBatchDuplicateKeyFallback forces a unique-key
// violation inside the multi-row insert path. The chunk must roll back to its
// savepoint and retry row-by-row: non-conflicting rows insert, while the
// conflicting row falls back to an update.
func TestStoreAttributesSetBatchDuplicateKeyFallback(t *testing.T) {
	db := InitDB("attr_batch_dup_fallback_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "batch_dup_entity",
		AttributeTableName: "batch_dup_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal("NewStore failed:", err)
	}

	ctx := context.Background()
	entity, err := store.EntityCreateWithType(ctx, "product")
	if err != nil {
		t.Fatal("EntityCreateWithType failed:", err)
	}
	if err := store.AttributeSetString(ctx, entity.ID(), "color", "red"); err != nil {
		t.Fatal("initial AttributeSetString failed:", err)
	}

	impl := store.(*storeImplementation)
	now := "2026-12-29 12:00:00"
	err = impl.db.Transaction(func(tx orm.Query) error {
		return impl.attributeInsertRowsWithFallback(tx, entity.ID(), []pendingAttributeInsert{
			newPendingAttributeInsert(entity.ID(), "size", "large", now),
			newPendingAttributeInsert(entity.ID(), "color", "blue", now),
			newPendingAttributeInsert(entity.ID(), "weight", "200", now),
		}, now)
	})
	if err != nil {
		t.Fatalf("batched duplicate fallback failed: %v", err)
	}

	for key, want := range map[string]string{"size": "large", "color": "blue", "weight": "200"} {
		got, exists, err := store.AttributeGetString(ctx, entity.ID(), key)
		if err != nil {
			t.Fatalf("AttributeGetString(%q) failed: %v", key, err)
		}
		if !exists || got != want {
			t.Fatalf("AttributeGetString(%q) = (%q, %v), want (%q, true)", key, got, exists, want)
		}
	}
}

func TestIsDuplicateKeyError(t *testing.T) {
	if isDuplicateKeyError(nil) {
		t.Error("nil error should not be classified as duplicate key")
	}
	if isDuplicateKeyError(errors.New("connection refused on port 1062")) {
		t.Error("unrelated error containing '1062' should not be classified as duplicate key")
	}
	for _, msg := range []string{
		"Error 1062 (23000): Duplicate entry 'e1-k1' for key 'uniq'",
		"constraint failed: UNIQUE constraint failed: attributes.entity_id, attributes.attribute_key",
		"pq: duplicate key value violates unique constraint \"attributes_entity_id_attribute_key_unique\" (SQLSTATE 23505)",
	} {
		if !isDuplicateKeyError(errors.New(msg)) {
			t.Errorf("expected duplicate key match for %q", msg)
		}
	}
}

// TestStoreAttributesSetUpdatesAllKeys verifies that a second AttributesSet call
// updates EVERY key, not just the first one iterated. Regression test for a bug
// where the transaction query's WHERE clauses accumulated across loop
// iterations: the first key's find-then-update ran correctly, but every
// subsequent key matched zero rows (contradictory accumulated wheres), fell
// into the insert path, hit the unique (entity_id, attribute_key) constraint,
// rolled back to the savepoint, and ran a fallback update that again matched
// zero rows — silently updating only one attribute per call.
func TestStoreAttributesSetUpdatesAllKeys(t *testing.T) {
	db := InitDB("attr_set_updates_all_keys_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "updall_entity",
		AttributeTableName: "updall_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal("NewStore failed:", err)
	}

	ctx := context.Background()

	entity, err := store.EntityCreateWithType(ctx, "product")
	if err != nil {
		t.Fatal("EntityCreateWithType failed:", err)
	}

	initial := map[string]string{
		"color":    "red",
		"size":     "small",
		"material": "cotton",
	}
	if err := store.AttributesSet(ctx, entity.ID(), initial); err != nil {
		t.Fatal("initial AttributesSet failed:", err)
	}

	for k, want := range initial {
		got, exists, err := store.AttributeGetString(ctx, entity.ID(), k)
		if err != nil {
			t.Fatalf("AttributeGetString(%q) failed: %v", k, err)
		}
		if !exists || got != want {
			t.Fatalf("after initial set: key %q = %q (exists=%v), want %q", k, got, exists, want)
		}
	}

	updated := map[string]string{
		"color":    "blue",
		"size":     "large",
		"material": "wool",
	}
	if err := store.AttributesSet(ctx, entity.ID(), updated); err != nil {
		t.Fatal("second AttributesSet failed:", err)
	}

	for k, want := range updated {
		got, exists, err := store.AttributeGetString(ctx, entity.ID(), k)
		if err != nil {
			t.Fatalf("AttributeGetString(%q) failed: %v", k, err)
		}
		if !exists {
			t.Fatalf("after update: key %q does not exist", k)
		}
		if got != want {
			t.Fatalf("after update: key %q = %q, want %q — only one attribute was actually updated", k, got, want)
		}
	}
}

func TestStoreAttributeCompareAndSwap(t *testing.T) {
	db := InitDB("store_attr_cas_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "attr_cas_entity",
		AttributeTableName: "attr_cas_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	entityID := "cas-entity"

	if err := store.AttributeSetString(ctx, entityID, "status", "unclaimed"); err != nil {
		t.Fatal("AttributeSetString failed:", err)
	}

	// Wrong expected value — swap must not apply
	swapped, err := store.AttributeCompareAndSwap(ctx, entityID, "status", "claimed", "stolen")
	if err != nil {
		t.Fatal("AttributeCompareAndSwap failed:", err)
	}
	if swapped {
		t.Fatal("Expected swapped=false for mismatched expected value")
	}
	if v, _, _ := store.AttributeGetString(ctx, entityID, "status"); v != "unclaimed" {
		t.Fatalf("value changed on failed CAS: got %q", v)
	}

	// Correct expected value — swap applies
	swapped, err = store.AttributeCompareAndSwap(ctx, entityID, "status", "unclaimed", "claimed")
	if err != nil {
		t.Fatal("AttributeCompareAndSwap failed:", err)
	}
	if !swapped {
		t.Fatal("Expected swapped=true")
	}
	if v, _, _ := store.AttributeGetString(ctx, entityID, "status"); v != "claimed" {
		t.Fatalf("expected %q, got %q", "claimed", v)
	}

	// Second identical claim loses (claim semantics)
	swapped, err = store.AttributeCompareAndSwap(ctx, entityID, "status", "unclaimed", "claimed")
	if err != nil {
		t.Fatal("AttributeCompareAndSwap failed:", err)
	}
	if swapped {
		t.Fatal("Expected swapped=false — already claimed")
	}

	// Missing attribute — no-op
	swapped, err = store.AttributeCompareAndSwap(ctx, entityID, "missing", "x", "y")
	if err != nil {
		t.Fatal("AttributeCompareAndSwap failed:", err)
	}
	if swapped {
		t.Fatal("Expected swapped=false for missing attribute")
	}
}

func TestStoreTransaction(t *testing.T) {
	db := InitDB("store_tx_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "tx_entity",
		AttributeTableName: "tx_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	// Commit path: writes inside fn persist after return
	err = store.Transaction(ctx, func(txStore StoreInterface) error {
		if err := txStore.AttributeSetString(ctx, "tx-entity", "k1", "v1"); err != nil {
			return err
		}
		return txStore.AttributeSetString(ctx, "tx-entity", "k2", "v2")
	})
	if err != nil {
		t.Fatal("Transaction failed:", err)
	}
	if v, exists, _ := store.AttributeGetString(ctx, "tx-entity", "k1"); !exists || v != "v1" {
		t.Fatalf("k1 not committed: exists=%v v=%q", exists, v)
	}
	if v, exists, _ := store.AttributeGetString(ctx, "tx-entity", "k2"); !exists || v != "v2" {
		t.Fatalf("k2 not committed: exists=%v v=%q", exists, v)
	}

	// Rollback path: error inside fn undoes all writes
	err = store.Transaction(ctx, func(txStore StoreInterface) error {
		if err := txStore.AttributeSetString(ctx, "tx-entity", "k1", "changed"); err != nil {
			return err
		}
		if err := txStore.AttributeSetString(ctx, "tx-entity", "k3", "v3"); err != nil {
			return err
		}
		return errors.New("abort")
	})
	if err == nil {
		t.Fatal("expected Transaction to return the abort error")
	}
	if v, _, _ := store.AttributeGetString(ctx, "tx-entity", "k1"); v != "v1" {
		t.Fatalf("k1 not rolled back: %q", v)
	}
	if _, exists, _ := store.AttributeGetString(ctx, "tx-entity", "k3"); exists {
		t.Fatal("k3 persisted despite rollback")
	}

	// Nested transaction rejected
	err = store.Transaction(ctx, func(txStore StoreInterface) error {
		return txStore.Transaction(ctx, func(StoreInterface) error { return nil })
	})
	if err == nil {
		t.Fatal("expected nested Transaction to be rejected")
	}
}

// TestStoreAttributesSetBatchedInserts exercises the chunked multi-row
// insert path: with the chunk size forced below the attribute count, a
// single AttributesSet must still write every row, and a mixed
// insert/update call must update existing keys while inserting new ones.
func TestStoreAttributesSetBatchedInserts(t *testing.T) {
	db := InitDB("attr_batch_insert_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "batch_entity",
		AttributeTableName: "batch_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal("NewStore failed:", err)
	}

	previousChunkSize := attributeWriteChunkSize
	attributeWriteChunkSize = 2
	defer func() { attributeWriteChunkSize = previousChunkSize }()

	ctx := context.Background()
	entity, err := store.EntityCreateWithType(ctx, "product")
	if err != nil {
		t.Fatal("EntityCreateWithType failed:", err)
	}

	queryLog := store.(*storeImplementation).db
	queryLog.EnableQueryLog()
	queryLog.FlushQueryLog()

	initial := map[string]string{
		"k1": "v1", "k2": "v2", "k3": "v3", "k4": "v4", "k5": "v5",
	}
	if err := store.AttributesSet(ctx, entity.ID(), initial); err != nil {
		t.Fatal("batched AttributesSet failed:", err)
	}

	// Result correctness alone cannot prove chunking. Five keys at chunk size
	// two must produce three lookup SELECTs and three multi-row INSERTs, with
	// each statement staying within its chunk's placeholder budget.
	var lookupQueries, insertQueries int
	for _, q := range queryLog.GetQueryLog() {
		if !strings.Contains(q.Query, "batch_attribute") {
			continue
		}
		upper := strings.ToUpper(q.Query)
		placeholders := strings.Count(q.Query, "?")
		switch {
		case strings.HasPrefix(upper, "SELECT") && strings.Contains(upper, " IN "):
			lookupQueries++
			if placeholders > 3 {
				t.Errorf("lookup query used %d placeholders, want at most 3: %s", placeholders, q.Query)
			}
		case strings.HasPrefix(upper, "INSERT INTO"):
			insertQueries++
			if placeholders > 12 {
				t.Errorf("insert query used %d placeholders, want at most 12: %s", placeholders, q.Query)
			}
		}
	}
	if lookupQueries != 3 {
		t.Errorf("expected 3 chunked lookup queries, got %d", lookupQueries)
	}
	if insertQueries != 3 {
		t.Errorf("expected 3 chunked multi-row inserts, got %d", insertQueries)
	}
	for k, want := range initial {
		got, exists, err := store.AttributeGetString(ctx, entity.ID(), k)
		if err != nil {
			t.Fatalf("AttributeGetString(%q) failed: %v", k, err)
		}
		if !exists || got != want {
			t.Fatalf("key %q = %q (exists=%v), want %q", k, got, exists, want)
		}
	}

	// Mixed call: k1/k3 update in place, k6/k7 insert through the
	// chunked path, k2 stays untouched.
	mixed := map[string]string{
		"k1": "v1x", "k3": "v3x", "k6": "v6", "k7": "v7",
	}
	if err := store.AttributesSet(ctx, entity.ID(), mixed); err != nil {
		t.Fatal("mixed AttributesSet failed:", err)
	}
	for k, want := range map[string]string{
		"k1": "v1x", "k2": "v2", "k3": "v3x", "k4": "v4", "k5": "v5", "k6": "v6", "k7": "v7",
	} {
		got, exists, err := store.AttributeGetString(ctx, entity.ID(), k)
		if err != nil {
			t.Fatalf("AttributeGetString(%q) failed: %v", k, err)
		}
		if !exists || got != want {
			t.Fatalf("key %q = %q (exists=%v), want %q", k, got, exists, want)
		}
	}
}

// attributeKeyIndexed reports whether the table has a single-column index
// on attribute_key (the lookup index added for attribute-filtered queries).
func attributeKeyIndexed(t *testing.T, db *sql.DB, table string) bool {
	t.Helper()
	rows, err := db.Query("PRAGMA index_list(" + table + ")")
	if err != nil {
		t.Fatalf("PRAGMA index_list(%s) failed: %v", table, err)
	}
	defer rows.Close()
	type idx struct {
		name   string
		unique int
	}
	var indexes []idx
	for rows.Next() {
		var seq, unique, partial int
		var name, origin string
		if err := rows.Scan(&seq, &name, &unique, &origin, &partial); err != nil {
			t.Fatalf("index_list scan failed: %v", err)
		}
		indexes = append(indexes, idx{name: name, unique: unique})
	}
	for _, in := range indexes {
		if in.unique == 1 && strings.HasSuffix(in.name, "attribute_key") {
			// The (entity_id, attribute_key) UNIQUE index leads with
			// entity_id and does not serve key-only lookups.
			continue
		}
		colRows, err := db.Query("PRAGMA index_info(" + in.name + ")")
		if err != nil {
			t.Fatalf("PRAGMA index_info(%s) failed: %v", in.name, err)
		}
		var cols []string
		for colRows.Next() {
			var seqno, cid int
			var name string
			if err := colRows.Scan(&seqno, &cid, &name); err != nil {
				colRows.Close()
				t.Fatalf("index_info scan failed: %v", err)
			}
			cols = append(cols, name)
		}
		colRows.Close()
		if len(cols) == 1 && cols[0] == COLUMN_ATTRIBUTE_KEY {
			return true
		}
	}
	return false
}

// TestStoreAttributeKeyIndex verifies the attribute_key lookup index is
// created for new tables and added to pre-existing tables by MigrateUp.
func TestStoreAttributeKeyIndex(t *testing.T) {
	db := InitDB("attr_key_index_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "idx_entity",
		AttributeTableName: "idx_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal("NewStore failed:", err)
	}
	if !attributeKeyIndexed(t, db, store.GetAttributeTableName()) {
		t.Fatal("attribute_key index missing on freshly created table")
	}
	if err := store.MigrateUp(context.Background()); err != nil {
		t.Fatal("idempotent MigrateUp failed:", err)
	}

	// Simulate a table created before the index existed: drop the index,
	// then re-run MigrateUp — the ensure step must re-add it.
	if _, err := db.Exec("DROP INDEX idx_attribute_attribute_key_index"); err != nil {
		t.Fatalf("DROP INDEX failed: %v", err)
	}
	if attributeKeyIndexed(t, db, store.GetAttributeTableName()) {
		t.Fatal("attribute_key index still present after DROP INDEX")
	}
	if err := store.MigrateUp(context.Background()); err != nil {
		t.Fatal("MigrateUp failed:", err)
	}
	if !attributeKeyIndexed(t, db, store.GetAttributeTableName()) {
		t.Fatal("attribute_key index not restored by MigrateUp on existing table")
	}
}
