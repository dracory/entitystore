package entitystore

import (
	"context"
	"errors"

	"github.com/dracory/neat/contracts/database/orm"
	"github.com/dromara/carbon/v2"
)

// AttributeTrash moves an attribute to trash, preserving its entity ID, key,
// value, and timestamps so it can be restored later. Trashing a nonexistent
// attribute is an error — writing a stub tombstone instead would be
// unrecoverable data loss presented as success.
func (st *storeImplementation) AttributeTrash(ctx context.Context, id string, deletedBy string) error {
	if id == "" {
		return errors.New("attribute ID cannot be empty")
	}

	attrs, err := st.AttributeList(ctx, AttributeQuery().WithID(id).WithLimit(1))
	if err != nil {
		return err
	}
	if len(attrs) == 0 {
		return errors.New("attribute not found")
	}
	attr := attrs[0]

	now := carbon.Now(carbon.UTC).ToDateTimeString(carbon.UTC)

	return st.q().Transaction(func(tx orm.Query) error {
		if err := tx.Table(st.attributeTrashTableName).Create(map[string]any{
			COLUMN_ID:              attr.ID(),
			COLUMN_ENTITY_ID:       attr.GetEntityID(),
			COLUMN_ATTRIBUTE_KEY:   attr.GetKey(),
			COLUMN_ATTRIBUTE_VALUE: attr.GetValue(),
			COLUMN_CREATED_AT:      attr.GetCreatedAt(),
			COLUMN_UPDATED_AT:      attr.GetUpdatedAt(),
			COLUMN_DELETED_AT:      now,
			COLUMN_DELETED_BY:      deletedBy,
		}); err != nil {
			return err
		}

		_, err := tx.Table(st.attributeTableName).Where(COLUMN_ID+" = ?", id).Delete()
		return err
	})
}

// AttributeRestore restores an attribute from trash, preserving its original
// ID, entity ID, key, value, and creation timestamp. Returns an error when
// no trash entry exists for the ID.
func (st *storeImplementation) AttributeRestore(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("attribute ID cannot be empty")
	}

	var trashRows []attributeTrashRow
	if err := st.q().Table(st.attributeTrashTableName).Where(COLUMN_ID+" = ?", id).Limit(1).Get(&trashRows); err != nil {
		return err
	}
	if len(trashRows) == 0 {
		return errors.New("attribute trash entry not found")
	}
	trash := trashRows[0]

	now := carbon.Now(carbon.UTC).ToDateTimeString(carbon.UTC)

	return st.q().Transaction(func(tx orm.Query) error {
		if err := tx.Table(st.attributeTableName).Create(map[string]any{
			COLUMN_ID:              trash.ID,
			COLUMN_ENTITY_ID:       trash.EntityID,
			COLUMN_ATTRIBUTE_KEY:   trash.AttributeKey,
			COLUMN_ATTRIBUTE_VALUE: trash.AttributeValue,
			COLUMN_CREATED_AT:      trash.CreatedAt,
			COLUMN_UPDATED_AT:      now,
		}); err != nil {
			return err
		}

		_, err := tx.Table(st.attributeTrashTableName).Where(COLUMN_ID+" = ?", id).Delete()
		return err
	})
}
