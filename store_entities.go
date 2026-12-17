package entitystore

import (
	"context"
	"errors"
	"log"
	"uuid"

	"github.com/dracory/neat/contracts/database/orm"
	"github.com/dromara/carbon/v2"
)

// entityRow is used for scanning entity query results
type entityRow struct {
	ID           string `db:"id"`
	EntityType   string `db:"entity_type"`
	EntityHandle string `db:"entity_handle"`
	CreatedAt    string `db:"created_at"`
	UpdatedAt    string `db:"updated_at"`
}

// EntityCreate persists a new entity record to the database
func (st *storeImplementation) EntityCreate(ctx context.Context, entity EntityInterface) error {
	if entity == nil {
		return errors.New("entity cannot be nil")
	}

	if entity.ID() == "" {
		entity.SetID(uuid.NewV7().String())
	}

	if err := validateIDLength(entity.ID(), COLUMN_ID); err != nil {
		return err
	}

	if entity.GetCreatedAt() == "" {
		entity.SetCreatedAt(carbon.Now(carbon.UTC).ToDateTimeString(carbon.UTC))
	}

	if entity.GetUpdatedAt() == "" {
		entity.SetUpdatedAt(carbon.Now(carbon.UTC).ToDateTimeString(carbon.UTC))
	}

	row := entityPersistedRow(entity.Data())

	if st.GetDebug() {
		log.Println("EntityCreate:", row)
	}

	return st.q().Table(st.entityTableName).Create(row)
}

// EntityUpdate persists changes to an existing entity record
func (st *storeImplementation) EntityUpdate(ctx context.Context, entity EntityInterface) error {
	if entity == nil {
		return errors.New("entity cannot be nil")
	}

	if err := validateIDRequired(entity.ID(), COLUMN_ID); err != nil {
		return err
	}
	if err := validateIDLength(entity.ID(), COLUMN_ID); err != nil {
		return err
	}

	entity.SetUpdatedAt(carbon.Now(carbon.UTC).ToDateTimeString(carbon.UTC))

	row := entityPersistedRow(entity.Data())

	if st.GetDebug() {
		log.Println("EntityUpdate:", row)
	}

	_, err := st.q().Table(st.entityTableName).Where(COLUMN_ID+" = ?", entity.ID()).Update(row)
	return err
}

// entityPersistedRow projects an entity's data map onto the entity
// table's fixed columns. Temp keys (SetTempKey — e.g. attributes
// batch-prefetched by EntityList/EntityListByAttribute) live in the same
// data map but are NOT columns; persisting them verbatim would emit
// "no such column" errors on every dialect.
func entityPersistedRow(data map[string]string) map[string]any {
	row := make(map[string]any, 5)
	for _, col := range []string{COLUMN_ID, COLUMN_ENTITY_TYPE, COLUMN_ENTITY_HANDLE, COLUMN_CREATED_AT, COLUMN_UPDATED_AT} {
		if v, ok := data[col]; ok {
			row[col] = v
		}
	}
	return row
}

// EntityDelete permanently removes an entity record and its associated attributes by ID
func (st *storeImplementation) EntityDelete(ctx context.Context, id string) (bool, error) {
	if err := st.AttributesDeleteByEntityID(ctx, id); err != nil {
		return false, err
	}

	result, err := st.q().Table(st.entityTableName).Where(COLUMN_ID+" = ?", id).Delete()
	if err != nil {
		return false, err
	}

	return result.RowsAffected > 0, nil
}

// EntityFindByID finds an entity by its unique ID
func (st *storeImplementation) EntityFindByID(ctx context.Context, entityID string) (EntityInterface, error) {
	if entityID == "" {
		return nil, errors.New("entity ID cannot be empty")
	}

	list, err := st.EntityList(ctx, EntityQuery().
		WithID(entityID).
		WithLimit(1))

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return nil, nil
}

// EntityFindByHandle finds an entity by its type and handle
func (st *storeImplementation) EntityFindByHandle(ctx context.Context, entityType string, entityHandle string) (EntityInterface, error) {
	if entityType == "" {
		return nil, errors.New("entity type cannot be empty")
	}

	if entityHandle == "" {
		return nil, errors.New("entity handle cannot be empty")
	}

	list, err := st.EntityList(ctx, EntityQuery().
		WithEntityType(entityType).
		WithEntityHandle(entityHandle).
		WithLimit(1))

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return nil, nil
}

// applyEntityFilters applies the common filter clauses from a validated
// entity query to a query. Shared by EntityList and EntityCount to prevent
// filter drift.
func (st *storeImplementation) applyEntityFilters(q orm.Query, query EntityQueryInterface) orm.Query {
	if query.GetID() != "" {
		q = q.Where(COLUMN_ID+" = ?", query.GetID())
	}

	if len(query.GetIDs()) > 0 {
		ids := make([]any, len(query.GetIDs()))
		for i, id := range query.GetIDs() {
			ids[i] = id
		}
		q = q.WhereIn(COLUMN_ID, ids)
	}

	if query.GetEntityType() != "" {
		q = q.Where(COLUMN_ENTITY_TYPE+" = ?", query.GetEntityType())
	}

	if query.GetEntityHandle() != "" {
		q = q.Where(COLUMN_ENTITY_HANDLE+" = ?", query.GetEntityHandle())
	}

	q = applyTimeRange(q, COLUMN_CREATED_AT, query.GetCreatedAtGte(), query.GetCreatedAtLte())
	q = applyTimeRange(q, COLUMN_UPDATED_AT, query.GetUpdatedAtGte(), query.GetUpdatedAtLte())

	return q
}

// EntityList retrieves entities matching the given fluent query
func (st *storeImplementation) EntityList(ctx context.Context, query EntityQueryInterface) ([]EntityInterface, error) {
	if query == nil {
		return nil, errors.New("entity query cannot be nil")
	}

	if err := query.Validate(); err != nil {
		return nil, err
	}

	q := st.applyEntityFilters(st.q().Table(st.entityTableName), query)

	sortByColumn := COLUMN_ID
	sortOrder := "asc"

	if query.GetSortOrder() != "" {
		sortOrder = query.GetSortOrder()
	}

	if query.GetSortBy() != "" {
		sortByColumn = query.GetSortBy()
	}

	q = q.OrderBy(sortByColumn, sortOrder)

	if query.GetOffset() > 0 {
		q = q.Offset(int(query.GetOffset()))
	}

	if query.GetLimit() > 0 {
		q = q.Limit(int(query.GetLimit()))
	}

	var rows []entityRow
	if err := q.Get(&rows); err != nil {
		return nil, err
	}

	list := []EntityInterface{}
	for _, r := range rows {
		list = append(list, NewEntityFromExistingData(map[string]string{
			COLUMN_ID:            r.ID,
			COLUMN_ENTITY_TYPE:   r.EntityType,
			COLUMN_ENTITY_HANDLE: r.EntityHandle,
			COLUMN_CREATED_AT:    r.CreatedAt,
			COLUMN_UPDATED_AT:    r.UpdatedAt,
		}))
	}

	if query.HasPrefetchAttributes() && len(list) > 0 {
		if err := st.prefetchEntityAttributes(ctx, list, query.GetPrefetchAttributes()); err != nil {
			return nil, err
		}
	}

	return list, nil
}

// prefetchIDChunkSize caps how many entity IDs go into a single IN clause.
// Every driver limits bound parameters per statement (SQLite 999/32766,
// MySQL 65535), so an unchunked prefetch fails on large result sets.
// A variable, not a constant, so tests can exercise the multi-chunk path
// with a handful of rows.
var prefetchIDChunkSize = 500

// prefetchEntityAttributes batch-loads attributes for all entities in
// chunks and stores them as in-memory attributes (readable via GetTempKey).
// An empty attributeKeys slice loads every attribute; otherwise only the
// given keys are loaded.
func (st *storeImplementation) prefetchEntityAttributes(ctx context.Context, entities []EntityInterface, attributeKeys []string) error {
	ids := make([]any, 0, len(entities))
	byID := make(map[string]EntityInterface, len(entities))
	for _, e := range entities {
		ids = append(ids, e.ID())
		byID[e.ID()] = e
	}

	var keys []any
	if len(attributeKeys) > 0 {
		keys = make([]any, 0, len(attributeKeys))
		for _, k := range attributeKeys {
			keys = append(keys, k)
		}
	}

	var attrRows []attributeRow
	for start := 0; start < len(ids); start += prefetchIDChunkSize {
		end := min(start+prefetchIDChunkSize, len(ids))

		sel := st.q().Table(st.attributeTableName).
			Select(COLUMN_ENTITY_ID, COLUMN_ATTRIBUTE_KEY, COLUMN_ATTRIBUTE_VALUE).
			WhereIn(COLUMN_ENTITY_ID, ids[start:end])
		if len(keys) > 0 {
			sel = sel.WhereIn(COLUMN_ATTRIBUTE_KEY, keys)
		}

		var chunkRows []attributeRow
		if err := sel.Get(&chunkRows); err != nil {
			return err
		}
		attrRows = append(attrRows, chunkRows...)
	}

	for _, r := range attrRows {
		if e, ok := byID[r.EntityID]; ok {
			e.SetTempKey(r.AttributeKey, r.AttributeValue)
		}
	}
	return nil
}

// EntityCount counts entities matching the given fluent query
func (st *storeImplementation) EntityCount(ctx context.Context, query EntityQueryInterface) (int64, error) {
	if query == nil {
		return 0, errors.New("entity query cannot be nil")
	}

	if err := query.Validate(); err != nil {
		return 0, err
	}

	q := st.applyEntityFilters(st.q().Table(st.entityTableName), query)

	var count int64
	if err := q.Count(&count); err != nil {
		return 0, err
	}

	return count, nil
}

// EntityAttributeList retrieves all attributes for a given entity
func (st *storeImplementation) EntityAttributeList(ctx context.Context, entityID string) ([]AttributeInterface, error) {
	return st.AttributeList(ctx, AttributeQuery().WithEntityID(entityID))
}

// EntityFindByAttribute finds an entity by type and attribute key/value
func (st *storeImplementation) EntityFindByAttribute(ctx context.Context, entityType string, attributeKey string, attributeValue string) (EntityInterface, error) {
	results, err := st.EntityListByAttribute(ctx, entityType, attributeKey, attributeValue)
	if err != nil {
		return nil, err
	}
	if len(results) > 0 {
		return results[0], nil
	}
	return nil, nil
}

// EntityListByAttribute finds all entities of a type with a specific attribute value.
// Uses a single JOIN query to avoid the N+1 pattern of loading all entities then
// calling AttributeFind for each one.
func (st *storeImplementation) EntityListByAttribute(ctx context.Context, entityType string, attributeKey string, attributeValue string) ([]EntityInterface, error) {
	q := st.q().Table(st.entityTableName).
		Join(st.attributeTableName+" ON "+st.attributeTableName+"."+COLUMN_ENTITY_ID+" = "+st.entityTableName+"."+COLUMN_ID).
		Where(st.entityTableName+"."+COLUMN_ENTITY_TYPE+" = ?", entityType).
		Where(st.attributeTableName+"."+COLUMN_ATTRIBUTE_KEY+" = ?", attributeKey).
		Where(st.attributeTableName+"."+COLUMN_ATTRIBUTE_VALUE+" = ?", attributeValue).
		Select(
			st.entityTableName + "." + COLUMN_ID + ", " +
				st.entityTableName + "." + COLUMN_ENTITY_TYPE + ", " +
				st.entityTableName + "." + COLUMN_ENTITY_HANDLE + ", " +
				st.entityTableName + "." + COLUMN_CREATED_AT + ", " +
				st.entityTableName + "." + COLUMN_UPDATED_AT,
		).
		Group(st.entityTableName + "." + COLUMN_ID).
		Order(st.entityTableName + "." + COLUMN_ID + " asc")

	var rows []entityRow
	if err := q.Get(&rows); err != nil {
		return nil, err
	}

	list := []EntityInterface{}
	for _, r := range rows {
		list = append(list, NewEntityFromExistingData(map[string]string{
			COLUMN_ID:            r.ID,
			COLUMN_ENTITY_TYPE:   r.EntityType,
			COLUMN_ENTITY_HANDLE: r.EntityHandle,
			COLUMN_CREATED_AT:    r.CreatedAt,
			COLUMN_UPDATED_AT:    r.UpdatedAt,
		}))
	}

	// Batch-prefetch all attributes for the matched entities — callers of
	// this lookup almost always need the full attribute set, and loading
	// them per entity would reintroduce the N+1 the JOIN was meant to avoid.
	if len(list) > 0 {
		if err := st.prefetchEntityAttributes(ctx, list, nil); err != nil {
			return nil, err
		}
	}

	return list, nil
}

// EntityCreateWithType creates a new entity with only the type specified
func (st *storeImplementation) EntityCreateWithType(ctx context.Context, entityType string) (EntityInterface, error) {
	entity := NewEntity()
	entity.SetType(entityType)
	if err := st.EntityCreate(ctx, entity); err != nil {
		return entity, err
	}
	return entity, nil
}

// EntityCreateWithTypeAndAttributes creates a new entity with type and attributes
func (st *storeImplementation) EntityCreateWithTypeAndAttributes(ctx context.Context, entityType string, attributes map[string]string) (EntityInterface, error) {
	entity, err := st.EntityCreateWithType(ctx, entityType)
	if err != nil {
		return entity, err
	}

	if len(attributes) > 0 {
		if err := st.AttributesSet(ctx, entity.ID(), attributes); err != nil {
			return entity, err
		}
	}

	return entity, nil
}
