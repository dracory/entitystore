package entitystore

import (
	"context"
	"errors"

	"github.com/dracory/neat/contracts/database/orm"
	"github.com/dromara/carbon/v2"
)

// entityTrashRow is used for scanning entity trash query results
type entityTrashRow struct {
	ID           string `db:"id"`
	EntityType   string `db:"entity_type"`
	EntityHandle string `db:"entity_handle"`
	CreatedAt    string `db:"created_at"`
	UpdatedAt    string `db:"updated_at"`
	DeletedAt    string `db:"deleted_at"`
	DeletedBy    string `db:"deleted_by"`
}

// attributeTrashRow is used for scanning attribute trash query results
type attributeTrashRow struct {
	ID             string `db:"id"`
	EntityID       string `db:"entity_id"`
	AttributeKey   string `db:"attribute_key"`
	AttributeValue string `db:"attribute_value"`
	CreatedAt      string `db:"created_at"`
	UpdatedAt      string `db:"updated_at"`
	DeletedAt      string `db:"deleted_at"`
	DeletedBy      string `db:"deleted_by"`
}

// EntityTrash moves an entity and its attributes to trash
func (st *storeImplementation) EntityTrash(ctx context.Context, id string) (bool, error) {
	entity, err := st.EntityFindByID(ctx, id)
	if err != nil {
		return false, err
	}
	if entity == nil {
		return false, errors.New("entity not found")
	}

	attributes, err := st.AttributeList(ctx, AttributeQuery().WithEntityID(id))
	if err != nil {
		return false, err
	}

	now := carbon.Now(carbon.UTC).ToDateTimeString(carbon.UTC)

	// Copy to trash, then delete the originals — atomically, so a failure
	// midway can never leave the entity half-live half-trashed.
	err = st.q().Transaction(func(tx orm.Query) error {
		if err := tx.Table(st.entityTrashTableName).Create(map[string]any{
			COLUMN_ID:            entity.ID(),
			COLUMN_ENTITY_TYPE:   entity.GetType(),
			COLUMN_ENTITY_HANDLE: entity.GetHandle(),
			COLUMN_CREATED_AT:    entity.GetCreatedAt(),
			COLUMN_UPDATED_AT:    entity.GetUpdatedAt(),
			COLUMN_DELETED_AT:    now,
			COLUMN_DELETED_BY:    "",
		}); err != nil {
			return err
		}

		for _, attr := range attributes {
			if err := tx.Table(st.attributeTrashTableName).Create(map[string]any{
				COLUMN_ID:              attr.ID(),
				COLUMN_ENTITY_ID:       attr.GetEntityID(),
				COLUMN_ATTRIBUTE_KEY:   attr.GetKey(),
				COLUMN_ATTRIBUTE_VALUE: attr.GetValue(),
				COLUMN_CREATED_AT:      attr.GetCreatedAt(),
				COLUMN_UPDATED_AT:      attr.GetUpdatedAt(),
				COLUMN_DELETED_AT:      now,
				COLUMN_DELETED_BY:      "",
			}); err != nil {
				return err
			}
		}

		if _, err := tx.Table(st.attributeTableName).Where(COLUMN_ENTITY_ID+" = ?", id).Delete(); err != nil {
			return err
		}

		_, err := tx.Table(st.entityTableName).Where(COLUMN_ID+" = ?", id).Delete()
		return err
	})
	if err != nil {
		return false, err
	}

	return true, nil
}

// EntityRestore restores an entity and its attributes from trash, preserving
// the original IDs, type, handle, attribute key/values and creation
// timestamps. Returns an error when no trash entry exists for the ID —
// restoring nothing must never insert an empty stub row.
func (st *storeImplementation) EntityRestore(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("entity ID cannot be empty")
	}

	var trashRows []entityTrashRow
	if err := st.q().Table(st.entityTrashTableName).Where(COLUMN_ID+" = ?", id).Limit(1).Get(&trashRows); err != nil {
		return err
	}
	if len(trashRows) == 0 {
		return errors.New("entity trash entry not found")
	}
	trash := trashRows[0]

	var attrRows []attributeTrashRow
	if err := st.q().Table(st.attributeTrashTableName).Where(COLUMN_ENTITY_ID+" = ?", id).Get(&attrRows); err != nil {
		return err
	}

	now := carbon.Now(carbon.UTC).ToDateTimeString(carbon.UTC)

	return st.q().Transaction(func(tx orm.Query) error {
		if err := tx.Table(st.entityTableName).Create(map[string]any{
			COLUMN_ID:            trash.ID,
			COLUMN_ENTITY_TYPE:   trash.EntityType,
			COLUMN_ENTITY_HANDLE: trash.EntityHandle,
			COLUMN_CREATED_AT:    trash.CreatedAt,
			COLUMN_UPDATED_AT:    now,
		}); err != nil {
			return err
		}

		for _, a := range attrRows {
			if err := tx.Table(st.attributeTableName).Create(map[string]any{
				COLUMN_ID:              a.ID,
				COLUMN_ENTITY_ID:       a.EntityID,
				COLUMN_ATTRIBUTE_KEY:   a.AttributeKey,
				COLUMN_ATTRIBUTE_VALUE: a.AttributeValue,
				COLUMN_CREATED_AT:      a.CreatedAt,
				COLUMN_UPDATED_AT:      now,
			}); err != nil {
				return err
			}
		}

		if _, err := tx.Table(st.attributeTrashTableName).Where(COLUMN_ENTITY_ID+" = ?", id).Delete(); err != nil {
			return err
		}

		_, err := tx.Table(st.entityTrashTableName).Where(COLUMN_ID+" = ?", id).Delete()
		return err
	})
}
