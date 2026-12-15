package entitystore

import (
	"uuid"

	"github.com/dracory/dataobject"
	"github.com/dromara/carbon/v2"
)

// == TYPE ===================================================================

// attributeTrashImplementation represents a trashed attribute backed by a map[string]string
type attributeTrashImplementation struct {
	dataobject.DataObject
}

// == INTERFACE COMPLIANCE ===================================================

var _ AttributeTrashInterface = (*attributeTrashImplementation)(nil)

// == CONSTRUCTORS ===========================================================

// NewAttributeTrash creates a new attribute trash record with default values
// Generates a new UUID v7 and sets timestamps to the current time
func NewAttributeTrash() AttributeTrashInterface {
	o := &attributeTrashImplementation{}
	o.SetID(uuid.NewV7().String())
	o.SetEntityID("")
	o.SetKey("")
	o.SetValue("")
	o.SetCreatedAt(carbon.Now(carbon.UTC).ToDateTimeString(carbon.UTC))
	o.SetUpdatedAt(carbon.Now(carbon.UTC).ToDateTimeString(carbon.UTC))
	o.SetDeletedAt(carbon.Now(carbon.UTC).ToDateTimeString(carbon.UTC))
	o.SetDeletedBy("")
	return o
}

// NewAttributeTrashFromExistingData creates an attribute trash record from a raw data map (e.g., from DB rows)
// Used internally when hydrating trashed attributes from database results
func NewAttributeTrashFromExistingData(data map[string]string) AttributeTrashInterface {
	o := &attributeTrashImplementation{}
	o.Hydrate(normalizeDateTimeColumns(data))
	return o
}

// == GETTERS & SETTERS ======================================================

func (o *attributeTrashImplementation) GetID() string {
	return o.ID()
}

func (o *attributeTrashImplementation) GetEntityID() string {
	return o.Get(COLUMN_ENTITY_ID)
}

func (o *attributeTrashImplementation) SetEntityID(entityID string) AttributeTrashInterface {
	o.Set(COLUMN_ENTITY_ID, entityID)
	return o
}

func (o *attributeTrashImplementation) GetKey() string {
	return o.Get(COLUMN_ATTRIBUTE_KEY)
}

func (o *attributeTrashImplementation) SetKey(key string) AttributeTrashInterface {
	o.Set(COLUMN_ATTRIBUTE_KEY, key)
	return o
}

func (o *attributeTrashImplementation) GetValue() string {
	return o.Get(COLUMN_ATTRIBUTE_VALUE)
}

func (o *attributeTrashImplementation) SetValue(value string) AttributeTrashInterface {
	o.Set(COLUMN_ATTRIBUTE_VALUE, value)
	return o
}

func (o *attributeTrashImplementation) GetCreatedAt() string {
	return o.Get(COLUMN_CREATED_AT)
}

func (o *attributeTrashImplementation) SetCreatedAt(createdAt string) AttributeTrashInterface {
	o.Set(COLUMN_CREATED_AT, createdAt)
	return o
}

func (o *attributeTrashImplementation) GetCreatedAtCarbon() *carbon.Carbon {
	return carbon.Parse(o.GetCreatedAt(), carbon.UTC)
}

func (o *attributeTrashImplementation) GetUpdatedAt() string {
	return o.Get(COLUMN_UPDATED_AT)
}

func (o *attributeTrashImplementation) SetUpdatedAt(updatedAt string) AttributeTrashInterface {
	o.Set(COLUMN_UPDATED_AT, updatedAt)
	return o
}

func (o *attributeTrashImplementation) GetUpdatedAtCarbon() *carbon.Carbon {
	return carbon.Parse(o.GetUpdatedAt(), carbon.UTC)
}

func (o *attributeTrashImplementation) GetDeletedAt() string {
	return o.Get(COLUMN_DELETED_AT)
}

func (o *attributeTrashImplementation) SetDeletedAt(deletedAt string) AttributeTrashInterface {
	o.Set(COLUMN_DELETED_AT, deletedAt)
	return o
}

func (o *attributeTrashImplementation) GetDeletedAtCarbon() *carbon.Carbon {
	return carbon.Parse(o.GetDeletedAt(), carbon.UTC)
}

func (o *attributeTrashImplementation) GetDeletedBy() string {
	return o.Get(COLUMN_DELETED_BY)
}

func (o *attributeTrashImplementation) SetDeletedBy(deletedBy string) AttributeTrashInterface {
	o.Set(COLUMN_DELETED_BY, deletedBy)
	return o
}
