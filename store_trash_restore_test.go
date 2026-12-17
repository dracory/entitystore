package entitystore

import (
	"context"
	"testing"
)

// TestStoreEntityTrashRestoreRoundTrip verifies the full soft-delete cycle:
// trashing must preserve the entity's type, handle, timestamps and attributes
// in the trash tables, and restoring must bring all of them back — not a stub
// with type "unknown" and no attributes.
func TestStoreEntityTrashRestoreRoundTrip(t *testing.T) {
	db := InitDB("entity_trash_restore_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "tr_entity",
		AttributeTableName: "tr_attribute",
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
	entity.SetHandle("widget-1")
	if err := store.EntityUpdate(ctx, entity); err != nil {
		t.Fatal("EntityUpdate failed:", err)
	}
	if err := store.AttributeSetString(ctx, entity.ID(), "color", "red"); err != nil {
		t.Fatal("AttributeSetString failed:", err)
	}
	if err := store.AttributeSetString(ctx, entity.ID(), "name", "Widget"); err != nil {
		t.Fatal("AttributeSetString failed:", err)
	}

	createdAt := entity.GetCreatedAt()

	trashed, err := store.EntityTrash(ctx, entity.ID())
	if err != nil {
		t.Fatal("EntityTrash failed:", err)
	}
	if !trashed {
		t.Fatal("Expected trashed=true")
	}

	if found, _ := store.EntityFindByID(ctx, entity.ID()); found != nil {
		t.Fatal("Entity should be gone from the live table after trash")
	}

	if err := store.EntityRestore(ctx, entity.ID()); err != nil {
		t.Fatal("EntityRestore failed:", err)
	}

	restored, err := store.EntityFindByID(ctx, entity.ID())
	if err != nil {
		t.Fatal("EntityFindByID failed:", err)
	}
	if restored == nil {
		t.Fatal("Entity should be back after restore")
	}
	if restored.GetType() != "product" {
		t.Errorf("Expected restored type 'product', got %q", restored.GetType())
	}
	if restored.GetHandle() != "widget-1" {
		t.Errorf("Expected restored handle 'widget-1', got %q", restored.GetHandle())
	}
	if restored.GetCreatedAt() != createdAt {
		t.Errorf("Expected created_at preserved as %q, got %q", createdAt, restored.GetCreatedAt())
	}

	if v, exists, _ := store.AttributeGetString(ctx, entity.ID(), "color"); !exists || v != "red" {
		t.Errorf("Expected restored attribute color='red', got exists=%v v=%q", exists, v)
	}
	if v, exists, _ := store.AttributeGetString(ctx, entity.ID(), "name"); !exists || v != "Widget" {
		t.Errorf("Expected restored attribute name='Widget', got exists=%v v=%q", exists, v)
	}

	// Trash entries must be consumed by the restore — a second restore fails.
	if err := store.EntityRestore(ctx, entity.ID()); err == nil {
		t.Error("Expected error restoring an entity whose trash entry was already consumed")
	}
}

// TestStoreEntityRestoreNotFound ensures restoring a missing trash entry is
// an explicit error rather than silently inserting an empty stub row.
func TestStoreEntityRestoreNotFound(t *testing.T) {
	db := InitDB("entity_restore_notfound_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "nr_entity",
		AttributeTableName: "nr_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal("NewStore failed:", err)
	}

	err = store.EntityRestore(context.Background(), "does-not-exist")
	if err == nil {
		t.Fatal("Expected error restoring a nonexistent trash entry")
	}

	if found, _ := store.EntityFindByID(context.Background(), "does-not-exist"); found != nil {
		t.Fatal("No entity row should be created for a missing trash entry")
	}
}

// TestStoreAttributeTrashRestoreRoundTrip verifies trashing an attribute
// preserves its entity_id, key and value, and restore brings the identical
// attribute back. Trashing must never write a stub tombstone — that is
// unrecoverable data loss.
func TestStoreAttributeTrashRestoreRoundTrip(t *testing.T) {
	db := InitDB("attr_trash_restore_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "atr_entity",
		AttributeTableName: "atr_attribute",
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

	attr, err := store.AttributeFind(ctx, entity.ID(), "color")
	if err != nil || attr == nil {
		t.Fatal("AttributeFind failed:", err)
	}
	attrID := attr.ID()
	createdAt := attr.GetCreatedAt()

	if err := store.AttributeTrash(ctx, attrID, "tester"); err != nil {
		t.Fatal("AttributeTrash failed:", err)
	}

	if found, _ := store.AttributeFind(ctx, entity.ID(), "color"); found != nil {
		t.Fatal("Attribute should be gone from the live table after trash")
	}

	if err := store.AttributeRestore(ctx, attrID); err != nil {
		t.Fatal("AttributeRestore failed:", err)
	}

	restored, err := store.AttributeFind(ctx, entity.ID(), "color")
	if err != nil {
		t.Fatal("AttributeFind after restore failed:", err)
	}
	if restored == nil {
		t.Fatal("Attribute should be back after restore")
	}
	if restored.GetValue() != "red" {
		t.Errorf("Expected restored value 'red', got %q", restored.GetValue())
	}
	if restored.GetEntityID() != entity.ID() {
		t.Errorf("Expected restored entity_id %q, got %q", entity.ID(), restored.GetEntityID())
	}
	if restored.ID() != attrID {
		t.Errorf("Expected restored id %q, got %q", attrID, restored.ID())
	}
	if restored.GetCreatedAt() != createdAt {
		t.Errorf("Expected created_at preserved as %q, got %q", createdAt, restored.GetCreatedAt())
	}

	if err := store.AttributeRestore(ctx, attrID); err == nil {
		t.Error("Expected error restoring an attribute whose trash entry was already consumed")
	}
}

// TestStoreAttributeTrashNotFound ensures trashing a nonexistent attribute is
// an error — otherwise a stub tombstone with no data is written and the
// caller believes data was preserved.
func TestStoreAttributeTrashNotFound(t *testing.T) {
	db := InitDB("attr_trash_notfound_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "atn_entity",
		AttributeTableName: "atn_attribute",
		AutomigrateEnabled: true,
	})
	if err != nil {
		t.Fatal("NewStore failed:", err)
	}

	if err := store.AttributeTrash(context.Background(), "does-not-exist", "tester"); err == nil {
		t.Fatal("Expected error trashing a nonexistent attribute")
	}
}

// TestStoreEntityTrashRestoreInsideTransaction pins the nested-savepoint
// behavior: EntityTrash/EntityRestore run several statements that must join
// the caller's transaction (as a savepoint), not escape it.
func TestStoreEntityTrashRestoreInsideTransaction(t *testing.T) {
	db := InitDB("entity_trash_tx_test")

	store, err := NewStore(NewStoreOptions{
		DB:                 db,
		EntityTableName:    "ttx_entity",
		AttributeTableName: "ttx_attribute",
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
	entity.SetHandle("widget-tx")
	if err := store.EntityUpdate(ctx, entity); err != nil {
		t.Fatal("EntityUpdate failed:", err)
	}
	if err := store.AttributeSetString(ctx, entity.ID(), "color", "red"); err != nil {
		t.Fatal("AttributeSetString failed:", err)
	}

	err = store.Transaction(ctx, func(txStore StoreInterface) error {
		if _, err := txStore.EntityTrash(ctx, entity.ID()); err != nil {
			return err
		}
		return txStore.EntityRestore(ctx, entity.ID())
	})
	if err != nil {
		t.Fatal("trash+restore inside Transaction failed:", err)
	}

	restored, _ := store.EntityFindByID(ctx, entity.ID())
	if restored == nil {
		t.Fatal("Entity should be back after transactional trash+restore")
	}
	if restored.GetType() != "product" || restored.GetHandle() != "widget-tx" {
		t.Errorf("Restored entity lost data: type=%q handle=%q", restored.GetType(), restored.GetHandle())
	}
	if v, exists, _ := store.AttributeGetString(ctx, entity.ID(), "color"); !exists || v != "red" {
		t.Errorf("Expected attribute color='red' after transactional restore, got exists=%v v=%q", exists, v)
	}
}
