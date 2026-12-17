package entitystore

import (
	"context"
	"strings"
	"testing"
)

func TestStoreEntityCreate(t *testing.T) {
	db := InitDB("store_entity_create_test")
	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "entity_create_entity",
		AttributeTableName: "entity_create_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	entity := NewEntity()
	entity.SetType("product")
	entity.SetHandle("iphone-15")

	err = store.EntityCreate(context.Background(), entity)
	if err != nil {
		t.Fatal("EntityCreate failed:", err)
	}

	if entity.ID() == "" {
		t.Fatal("Entity ID should be generated")
	}
}

func TestStoreEntityFindByID(t *testing.T) {
	db := InitDB("store_entity_find_test")
	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "entity_find_entity",
		AttributeTableName: "entity_find_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	entity := NewEntity()
	entity.SetType("product")
	err = store.EntityCreate(context.Background(), entity)
	if err != nil {
		t.Fatal("EntityCreate failed:", err)
	}

	found, err := store.EntityFindByID(context.Background(), entity.ID())
	if err != nil {
		t.Fatal("EntityFindByID failed:", err)
	}
	if found == nil {
		t.Fatal("Entity should be found")
	}
}

func TestStoreEntityList(t *testing.T) {
	db := InitDB("store_entity_list_test")
	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "entity_list_entity",
		AttributeTableName: "entity_list_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 3; i++ {
		entity := NewEntity()
		entity.SetType("product")
		err = store.EntityCreate(context.Background(), entity)
		if err != nil {
			t.Fatal("EntityCreate failed:", err)
		}
	}

	list, err := store.EntityList(context.Background(), EntityQuery())
	if err != nil {
		t.Fatal("EntityList failed:", err)
	}
	if len(list) != 3 {
		t.Fatal("Expected 3 entities, got:", len(list))
	}
}

func TestStoreEntityListByAttributeErrorPropagation(t *testing.T) {
	db := InitDB("entity_list_by_attr_error_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "err_prop_entity",
		AttributeTableName: "err_prop_attribute",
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

	err = store.AttributeSetString(ctx, entity.ID(), "color", "red")
	if err != nil {
		t.Fatal("AttributeSetString failed:", err)
	}

	_, err = db.Exec("DROP TABLE err_prop_attribute")
	if err != nil {
		t.Fatal("DROP TABLE failed:", err)
	}

	results, err := store.EntityListByAttribute(ctx, "product", "color", "red")
	if err == nil {
		t.Fatal("Expected error when attributes table is missing, got nil. " +
			"EntityListByAttribute silently swallows database errors from AttributeFind.")
	}
	if results != nil {
		t.Fatalf("Expected nil results when error occurs, got %d entities", len(results))
	}
}

func TestStoreEntityDeleteCleansUpAttributes(t *testing.T) {
	db := InitDB("store_entity_delete_attr_test")
	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "delete_entity",
		AttributeTableName: "delete_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	entity, err := store.EntityCreateWithTypeAndAttributes(ctx, "product", map[string]string{
		"title": "Test Product",
		"sku":   "SKU-123",
	})
	if err != nil {
		t.Fatal("EntityCreateWithTypeAndAttributes failed:", err)
	}

	// Verify attributes were created
	attrs, err := store.EntityAttributeList(ctx, entity.ID())
	if err != nil {
		t.Fatal("EntityAttributeList failed:", err)
	}
	if len(attrs) != 2 {
		t.Fatalf("Expected 2 attributes, got %d", len(attrs))
	}

	// Perform hard delete on entity
	deleted, err := store.EntityDelete(ctx, entity.ID())
	if err != nil {
		t.Fatal("EntityDelete failed:", err)
	}
	if !deleted {
		t.Fatal("Expected EntityDelete to return true")
	}

	// Verify entity is deleted
	found, err := store.EntityFindByID(ctx, entity.ID())
	if err != nil {
		t.Fatal("EntityFindByID failed:", err)
	}
	if found != nil {
		t.Fatal("Entity should no longer exist")
	}

	// Verify attributes are also deleted (no orphaned attributes)
	attrsAfter, err := store.EntityAttributeList(ctx, entity.ID())
	if err != nil {
		t.Fatal("EntityAttributeList after delete failed:", err)
	}
	if len(attrsAfter) != 0 {
		t.Fatalf("Expected 0 attributes after EntityDelete, got %d orphaned attributes", len(attrsAfter))
	}
}

func TestStoreEntityListByAttributeJoin(t *testing.T) {
	db := InitDB("entity_list_by_attr_join_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "join_entity",
		AttributeTableName: "join_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal("NewStore failed:", err)
	}

	ctx := context.Background()

	// Create 5 products: 3 with color=red, 2 with color=blue
	for i := 0; i < 5; i++ {
		entity, err := store.EntityCreateWithType(ctx, "product")
		if err != nil {
			t.Fatal("EntityCreateWithType failed:", err)
		}
		color := "blue"
		if i < 3 {
			color = "red"
		}
		err = store.AttributeSetString(ctx, entity.ID(), "color", color)
		if err != nil {
			t.Fatal("AttributeSetString failed:", err)
		}
	}

	// Create an order with color=red to verify type filtering
	orderEntity, err := store.EntityCreateWithType(ctx, "order")
	if err != nil {
		t.Fatal("EntityCreateWithType failed:", err)
	}
	err = store.AttributeSetString(ctx, orderEntity.ID(), "color", "red")
	if err != nil {
		t.Fatal("AttributeSetString failed:", err)
	}

	// Query: products with color=red → should return exactly 3
	results, err := store.EntityListByAttribute(ctx, "product", "color", "red")
	if err != nil {
		t.Fatal("EntityListByAttribute failed:", err)
	}
	if len(results) != 3 {
		t.Fatalf("Expected 3 products with color=red, got %d", len(results))
	}

	// Verify all results are type "product"
	for _, e := range results {
		if e.GetType() != "product" {
			t.Fatalf("Expected all results to be type 'product', got '%s'", e.GetType())
		}
	}

	// Verify no duplicate entity IDs
	seen := make(map[string]bool)
	for _, e := range results {
		if seen[e.ID()] {
			t.Fatalf("Duplicate entity ID %s in results", e.ID())
		}
		seen[e.ID()] = true
	}

	// Query: products with color=blue → should return exactly 2
	resultsBlue, err := store.EntityListByAttribute(ctx, "product", "color", "blue")
	if err != nil {
		t.Fatal("EntityListByAttribute failed:", err)
	}
	if len(resultsBlue) != 2 {
		t.Fatalf("Expected 2 products with color=blue, got %d", len(resultsBlue))
	}

	// Query: orders with color=red → should return exactly 1
	resultsOrder, err := store.EntityListByAttribute(ctx, "order", "color", "red")
	if err != nil {
		t.Fatal("EntityListByAttribute failed:", err)
	}
	if len(resultsOrder) != 1 {
		t.Fatalf("Expected 1 order with color=red, got %d", len(resultsOrder))
	}

	// Query: products with non-existent value → should return 0
	resultsNone, err := store.EntityListByAttribute(ctx, "product", "color", "green")
	if err != nil {
		t.Fatal("EntityListByAttribute failed:", err)
	}
	if len(resultsNone) != 0 {
		t.Fatalf("Expected 0 products with color=green, got %d", len(resultsNone))
	}
}

// TestStoreEntityListByAttributePrefetchesAttributes ensures the JOIN lookup
// batch-loads each entity's attributes (GetTempKey) so callers don't fall
// back to one attribute query per entity — the N+1 that made remote MySQL
// workflow loads take ~30s.
func TestStoreEntityListByAttributePrefetchesAttributes(t *testing.T) {
	db := InitDB("entity_list_by_attr_prefetch_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "prefetch_entity",
		AttributeTableName: "prefetch_attribute",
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
		t.Fatal("AttributeSetString failed:", err)
	}
	if err := store.AttributeSetString(ctx, entity.ID(), "name", "Widget"); err != nil {
		t.Fatal("AttributeSetString failed:", err)
	}

	results, err := store.EntityListByAttribute(ctx, "product", "color", "red")
	if err != nil {
		t.Fatal("EntityListByAttribute failed:", err)
	}
	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}
	if got := results[0].GetTempKey("name"); got != "Widget" {
		t.Fatalf("Expected prefetched attribute name='Widget', got %q", got)
	}
	if got := results[0].GetTempKey("color"); got != "red" {
		t.Fatalf("Expected prefetched attribute color='red', got %q", got)
	}
}

// TestStoreEntityUpdateIgnoresTempKeys ensures EntityUpdate only writes
// the entity table's fixed columns. Entities hydrated with prefetched
// attributes carry those keys via SetTempKey in the same data map —
// persisting Data() verbatim used to emit "no such column" errors.
func TestStoreEntityUpdateIgnoresTempKeys(t *testing.T) {
	db := InitDB("entity_update_tempkeys_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "tempkey_entity",
		AttributeTableName: "tempkey_attribute",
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
		t.Fatal("AttributeSetString failed:", err)
	}

	// Hydrate via the prefetched list path, then update the entity —
	// the temp attribute keys must not leak into the UPDATE columns.
	list, err := store.EntityList(ctx, EntityQuery().
		WithEntityType("product").
		WithPrefetchAttributes())
	if err != nil {
		t.Fatal("EntityList failed:", err)
	}
	if len(list) != 1 {
		t.Fatalf("Expected 1 entity, got %d", len(list))
	}
	if got := list[0].GetTempKey("color"); got != "red" {
		t.Fatalf("Expected prefetched color='red', got %q", got)
	}

	list[0].SetHandle("widget-1")
	if err := store.EntityUpdate(ctx, list[0]); err != nil {
		t.Fatal("EntityUpdate with temp keys failed:", err)
	}

	reloaded, err := store.EntityFindByID(ctx, entity.ID())
	if err != nil {
		t.Fatal("EntityFindByID failed:", err)
	}
	if reloaded == nil {
		t.Fatal("Expected entity to exist after update")
	}
	if reloaded.GetHandle() != "widget-1" {
		t.Fatalf("Expected handle 'widget-1', got %q", reloaded.GetHandle())
	}
	if got := reloaded.GetTempKey("color"); got != "" {
		t.Fatalf("Temp key leaked into persisted entity: %q", got)
	}
}

// TestStorePrefetchChunksLargeIDLists pins the IN-clause chunking: with more
// entities than fit in one chunk, attributes must still be prefetched for
// every entity — an unchunked query would hit the driver's bound-parameter
// limit on large result sets, and a broken chunk loop would drop the tail.
func TestStorePrefetchChunksLargeIDLists(t *testing.T) {
	db := InitDB("prefetch_chunk_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "chunk_entity",
		AttributeTableName: "chunk_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal("NewStore failed:", err)
	}

	ctx := context.Background()

	// 5 entities, chunk size forced to 2 -> exercises 3 chunks.
	defer func() { prefetchIDChunkSize = 500 }()
	prefetchIDChunkSize = 2

	for _, handle := range []string{"a", "b", "c", "d", "e"} {
		entity, err := store.EntityCreateWithType(ctx, "product")
		if err != nil {
			t.Fatal("EntityCreateWithType failed:", err)
		}
		entity.SetHandle(handle)
		if err := store.EntityUpdate(ctx, entity); err != nil {
			t.Fatal("EntityUpdate failed:", err)
		}
		if err := store.AttributeSetString(ctx, entity.ID(), "name", handle); err != nil {
			t.Fatal("AttributeSetString failed:", err)
		}
	}

	queryLog := store.(*storeImplementation).db
	queryLog.EnableQueryLog()
	queryLog.FlushQueryLog()

	list, err := store.EntityList(ctx, EntityQuery().
		WithEntityType("product").
		WithPrefetchAttributes())
	if err != nil {
		t.Fatal("EntityList failed:", err)
	}
	if len(list) != 5 {
		t.Fatalf("Expected 5 entities, got %d", len(list))
	}

	// Result correctness alone cannot prove chunking, so count the prefetch
	// statements: 5 IDs at chunk size 2 must produce exactly 3 IN-queries,
	// each binding at most 2 IDs.
	var prefetchQueries int
	for _, q := range queryLog.GetQueryLog() {
		if !strings.Contains(q.Query, "chunk_attribute") || !strings.Contains(q.Query, " IN ") {
			continue
		}
		prefetchQueries++
		if len(q.Bindings) > 2 {
			t.Errorf("prefetch query bound %d IDs, want at most 2: %s", len(q.Bindings), q.Query)
		}
	}
	if prefetchQueries != 3 {
		t.Errorf("expected 3 chunked prefetch queries, got %d", prefetchQueries)
	}

	for _, entity := range list {
		want := entity.GetHandle()
		if got := entity.GetTempKey("name"); got != want {
			t.Errorf("Entity %q: expected prefetched name=%q, got %q", want, want, got)
		}
	}
}
