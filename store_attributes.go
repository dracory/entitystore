package entitystore

import (
	"context"
	"errors"
	"log"
	"sort"
	"strconv"
	"strings"
	"uuid"

	"github.com/dracory/neat/contracts/database/orm"
	"github.com/dromara/carbon/v2"
)

// attributeRow is used for scanning attribute query results
type attributeRow struct {
	ID             string `db:"id"`
	EntityID       string `db:"entity_id"`
	AttributeKey   string `db:"attribute_key"`
	AttributeValue string `db:"attribute_value"`
	CreatedAt      string `db:"created_at"`
	UpdatedAt      string `db:"updated_at"`
}

// AttributeCreate persists a new attribute record to the database
func (st *storeImplementation) AttributeCreate(ctx context.Context, attribute AttributeInterface) error {
	if attribute == nil {
		return errors.New("attribute cannot be nil")
	}

	if attribute.ID() == "" {
		attribute.SetID(uuid.NewV7().String())
	}

	if err := validateIDLength(attribute.ID(), COLUMN_ID); err != nil {
		return err
	}
	if err := validateIDLength(attribute.GetEntityID(), COLUMN_ENTITY_ID); err != nil {
		return err
	}

	if attribute.GetCreatedAt() == "" {
		attribute.SetCreatedAt(carbon.Now(carbon.UTC).ToDateTimeString(carbon.UTC))
	}

	if attribute.GetUpdatedAt() == "" {
		attribute.SetUpdatedAt(carbon.Now(carbon.UTC).ToDateTimeString(carbon.UTC))
	}

	row := map[string]any{}
	for k, v := range attribute.Data() {
		row[k] = v
	}

	if st.GetDebug() {
		log.Println("AttributeCreate:", row)
	}

	return st.q().Table(st.attributeTableName).Create(row)
}

// AttributeUpdate persists changes to an existing attribute record
func (st *storeImplementation) AttributeUpdate(ctx context.Context, attribute AttributeInterface) error {
	if attribute == nil {
		return errors.New("attribute cannot be nil")
	}

	if err := validateIDRequired(attribute.ID(), COLUMN_ID); err != nil {
		return err
	}
	if err := validateIDLength(attribute.ID(), COLUMN_ID); err != nil {
		return err
	}
	if err := validateIDLength(attribute.GetEntityID(), COLUMN_ENTITY_ID); err != nil {
		return err
	}

	attribute.SetUpdatedAt(carbon.Now(carbon.UTC).ToDateTimeString(carbon.UTC))

	row := map[string]any{}
	for k, v := range attribute.Data() {
		row[k] = v
	}

	if st.GetDebug() {
		log.Println("AttributeUpdate:", row)
	}

	_, err := st.q().Table(st.attributeTableName).Where(COLUMN_ID+" = ?", attribute.ID()).Update(row)
	return err
}

// AttributeCompareAndSwap updates an entity's attribute value only if the
// current value equals expectedValue; returns true when the swap applied.
// Implemented as a single conditional UPDATE — atomic on all dialects.
func (st *storeImplementation) AttributeCompareAndSwap(ctx context.Context, entityID string, attributeKey string, expectedValue string, newValue string) (bool, error) {
	if err := validateIDLength(entityID, COLUMN_ENTITY_ID); err != nil {
		return false, err
	}

	res, err := st.q().Table(st.attributeTableName).
		Where(COLUMN_ENTITY_ID+" = ? AND "+COLUMN_ATTRIBUTE_KEY+" = ? AND "+COLUMN_ATTRIBUTE_VALUE+" = ?", entityID, attributeKey, expectedValue).
		Update(map[string]any{
			COLUMN_ATTRIBUTE_VALUE: newValue,
			COLUMN_UPDATED_AT:      carbon.Now(carbon.UTC).ToDateTimeString(carbon.UTC),
		})
	if err != nil {
		return false, err
	}

	return res.RowsAffected > 0, nil
}

// AttributeDelete permanently removes an attribute record by ID
func (st *storeImplementation) AttributeDelete(ctx context.Context, id string) error {
	_, err := st.q().Table(st.attributeTableName).Where(COLUMN_ID+" = ?", id).Delete()
	return err
}

// AttributesDeleteByEntityID permanently removes all attributes for a given entity
func (st *storeImplementation) AttributesDeleteByEntityID(ctx context.Context, entityID string) error {
	_, err := st.q().Table(st.attributeTableName).Where(COLUMN_ENTITY_ID+" = ?", entityID).Delete()
	return err
}

// AttributeFind retrieves a single attribute by entity ID and attribute key
func (st *storeImplementation) AttributeFind(ctx context.Context, entityID string, attributeKey string) (AttributeInterface, error) {
	if entityID == "" {
		return nil, errors.New("entity id cannot be empty")
	}

	if attributeKey == "" {
		return nil, errors.New("attribute key cannot be empty")
	}

	list, err := st.AttributeList(ctx, AttributeQuery().
		WithEntityID(entityID).
		WithAttributeKey(attributeKey).
		WithLimit(1))

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return nil, nil
}

// AttributeFindByHandle retrieves an attribute by entity type, handle, and attribute key
func (st *storeImplementation) AttributeFindByHandle(ctx context.Context, entityType string, entityHandle string, attributeKey string) (AttributeInterface, error) {
	if entityType == "" {
		return nil, errors.New("entity type cannot be empty")
	}

	if entityHandle == "" {
		return nil, errors.New("entity handle cannot be empty")
	}

	if attributeKey == "" {
		return nil, errors.New("attribute key cannot be empty")
	}

	list, err := st.AttributeList(ctx, AttributeQuery().
		WithEntityType(entityType).
		WithEntityHandle(entityHandle).
		WithAttributeKey(attributeKey).
		WithLimit(1))

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return nil, nil
}

// applyAttributeFilters applies the common filter clauses from a validated
// attribute query to a query. Shared by AttributeList and AttributeCount to
// prevent filter drift. When hasJoin is true, column references are
// table-qualified to avoid ambiguity.
func (st *storeImplementation) applyAttributeFilters(q orm.Query, query AttributeQueryInterface, hasJoin bool) orm.Query {
	if query.GetID() != "" {
		q = q.Where(st.attributeTableName+"."+COLUMN_ID+" = ?", query.GetID())
	}

	if len(query.GetIDs()) > 0 {
		ids := make([]any, len(query.GetIDs()))
		for i, id := range query.GetIDs() {
			ids[i] = id
		}
		q = q.WhereIn(st.attributeTableName+"."+COLUMN_ID, ids)
	}

	if query.GetEntityID() != "" {
		q = q.Where(st.attributeTableName+"."+COLUMN_ENTITY_ID+" = ?", query.GetEntityID())
	}

	if len(query.GetEntityIDs()) > 0 {
		ids := make([]any, len(query.GetEntityIDs()))
		for i, id := range query.GetEntityIDs() {
			ids[i] = id
		}
		q = q.WhereIn(st.attributeTableName+"."+COLUMN_ENTITY_ID, ids)
	}

	if query.GetAttributeKey() != "" {
		q = q.Where(st.attributeTableName+"."+COLUMN_ATTRIBUTE_KEY+" = ?", query.GetAttributeKey())
	}

	if len(query.GetAttributeKeys()) > 0 {
		keys := make([]any, len(query.GetAttributeKeys()))
		for i, k := range query.GetAttributeKeys() {
			keys[i] = k
		}
		q = q.WhereIn(st.attributeTableName+"."+COLUMN_ATTRIBUTE_KEY, keys)
	}

	keyCol := st.attributeTableName + "." + COLUMN_ATTRIBUTE_KEY
	if query.GetAttributeKeyLike() != "" {
		q = q.WhereLike(keyCol, query.GetAttributeKeyLike())
	}
	if query.GetAttributeKeyStartsWith() != "" {
		q = q.WhereStartsWith(keyCol, query.GetAttributeKeyStartsWith())
	}
	if query.GetAttributeKeyEndsWith() != "" {
		q = q.WhereEndsWith(keyCol, query.GetAttributeKeyEndsWith())
	}
	if query.GetAttributeKeyContains() != "" {
		q = q.WhereContains(keyCol, query.GetAttributeKeyContains())
	}

	if query.GetEntityType() != "" {
		q = q.Where(st.entityTableName+"."+COLUMN_ENTITY_TYPE+" = ?", query.GetEntityType())
	}

	if query.GetEntityHandle() != "" {
		q = q.Where(st.entityTableName+"."+COLUMN_ENTITY_HANDLE+" = ?", query.GetEntityHandle())
	}

	q = applyTimeRange(q, st.attributeTableName+"."+COLUMN_CREATED_AT, query.GetCreatedAtGte(), query.GetCreatedAtLte())
	q = applyTimeRange(q, st.attributeTableName+"."+COLUMN_UPDATED_AT, query.GetUpdatedAtGte(), query.GetUpdatedAtLte())

	return q
}

// AttributeList retrieves attributes matching the given query options.
// When EntityType or EntityHandle is set, the query joins the entities table
// (WP posts/postmeta pattern) to filter attributes by the parent entity's
// type or handle. This avoids N+1 query patterns when loading attributes for
// a specific entity type.
func (st *storeImplementation) AttributeList(ctx context.Context, query AttributeQueryInterface) ([]AttributeInterface, error) {
	if query == nil {
		return nil, errors.New("attribute query cannot be nil")
	}

	if err := query.Validate(); err != nil {
		return nil, err
	}

	q := st.q().Table(st.attributeTableName)

	// Join entities table when filtering by EntityType or EntityHandle
	// (WP wp_postmeta JOIN wp_posts ON post_id = id pattern)
	hasJoin := query.GetEntityType() != "" || query.GetEntityHandle() != ""

	if hasJoin {
		q = q.Join(st.entityTableName + " ON " + st.attributeTableName + "." + COLUMN_ENTITY_ID + " = " + st.entityTableName + "." + COLUMN_ID)

		// Explicit column selection to avoid ambiguous column names (id, created_at,
		// updated_at exist in both tables). Without this, SELECT * on a JOIN fails
		// on MySQL/PostgreSQL with "ambiguous column name" — SQLite silently picks
		// the first table's columns, masking the bug in tests.
		q = q.Select(
			st.attributeTableName + "." + COLUMN_ID + ", " +
				st.attributeTableName + "." + COLUMN_ENTITY_ID + ", " +
				st.attributeTableName + "." + COLUMN_ATTRIBUTE_KEY + ", " +
				st.attributeTableName + "." + COLUMN_ATTRIBUTE_VALUE + ", " +
				st.attributeTableName + "." + COLUMN_CREATED_AT + ", " +
				st.attributeTableName + "." + COLUMN_UPDATED_AT,
		)
	}

	q = st.applyAttributeFilters(q, query, hasJoin)

	sortByColumn := COLUMN_ID
	sortOrder := "asc"

	if query.GetSortOrder() != "" {
		sortOrder = query.GetSortOrder()
	}

	if query.GetSortBy() != "" {
		sortByColumn = query.GetSortBy()
	}

	// Use Order (not OrderBy) when JOIN is active to allow table-qualified column
	// names. OrderBy rejects dotted identifiers via isSimpleIdentifier, which
	// would silently drop the ORDER BY clause. Order uses isValidColumnReference
	// which accepts "table.column" format.
	if hasJoin {
		q = q.Order(st.attributeTableName + "." + sortByColumn + " " + sortOrder)
	} else {
		q = q.OrderBy(sortByColumn, sortOrder)
	}

	if query.GetOffset() > 0 {
		q = q.Offset(int(query.GetOffset()))
	}

	if query.GetLimit() > 0 {
		q = q.Limit(int(query.GetLimit()))
	}

	var rows []attributeRow
	if err := q.Get(&rows); err != nil {
		return nil, err
	}

	var list []AttributeInterface
	for _, r := range rows {
		list = append(list, NewAttributeFromExistingData(map[string]string{
			COLUMN_ID:              r.ID,
			COLUMN_ENTITY_ID:       r.EntityID,
			COLUMN_ATTRIBUTE_KEY:   r.AttributeKey,
			COLUMN_ATTRIBUTE_VALUE: r.AttributeValue,
			COLUMN_CREATED_AT:      r.CreatedAt,
			COLUMN_UPDATED_AT:      r.UpdatedAt,
		}))
	}

	return list, nil
}

// AttributeCount counts attributes matching the given query options.
// Applies the same filters as AttributeList but returns a count instead of rows.
func (st *storeImplementation) AttributeCount(ctx context.Context, query AttributeQueryInterface) (int64, error) {
	if query == nil {
		return 0, errors.New("attribute query cannot be nil")
	}

	if err := query.Validate(); err != nil {
		return 0, err
	}

	q := st.q().Table(st.attributeTableName)

	hasJoin := query.GetEntityType() != "" || query.GetEntityHandle() != ""

	if hasJoin {
		q = q.Join(st.entityTableName + " ON " + st.attributeTableName + "." + COLUMN_ENTITY_ID + " = " + st.entityTableName + "." + COLUMN_ID)
	}

	q = st.applyAttributeFilters(q, query, hasJoin)

	var count int64
	if err := q.Count(&count); err != nil {
		return 0, err
	}

	return count, nil
}

// attributeGroupRow is used for scanning AttributeGroupBy results
type attributeGroupRow struct {
	Value  string `db:"attribute_value"`
	Result string `db:"result"`
}

// AttributeGroupBy groups attributes by attribute_value and applies the
// query's aggregate function (AGGREGATE_COUNT when unset), returning
// map[attribute_value]result. The result is int64 for count, float64 for
// sum, string for min/max, and the value itself for distinct.
func (st *storeImplementation) AttributeGroupBy(ctx context.Context, query AttributeQueryInterface) (map[string]any, error) {
	if query == nil {
		return nil, errors.New("attribute query cannot be nil")
	}

	if err := query.Validate(); err != nil {
		return nil, err
	}

	aggregate := query.GetAggregate()
	if aggregate == "" {
		aggregate = AGGREGATE_COUNT
	}

	valueCol := st.attributeTableName + "." + COLUMN_ATTRIBUTE_VALUE

	var expr string
	switch aggregate {
	case AGGREGATE_COUNT:
		expr = "COUNT(*) AS \"result\""
	case AGGREGATE_SUM:
		expr = "SUM(CAST(" + valueCol + " AS NUMERIC)) AS \"result\""
	case AGGREGATE_MIN:
		expr = "MIN(" + valueCol + ") AS \"result\""
	case AGGREGATE_MAX:
		expr = "MAX(" + valueCol + ") AS \"result\""
	case AGGREGATE_DISTINCT:
		expr = valueCol + " AS \"result\""
	}

	q := st.q().Table(st.attributeTableName).
		Select(valueCol + ", " + expr).
		Group(valueCol)

	hasJoin := query.GetEntityType() != "" || query.GetEntityHandle() != ""
	if hasJoin {
		q = q.Join(st.entityTableName + " ON " + st.attributeTableName + "." + COLUMN_ENTITY_ID + " = " + st.entityTableName + "." + COLUMN_ID)
	}

	q = st.applyAttributeFilters(q, query, hasJoin)

	var rows []attributeGroupRow
	if err := q.Get(&rows); err != nil {
		return nil, err
	}

	result := map[string]any{}
	for _, r := range rows {
		switch aggregate {
		case AGGREGATE_COUNT:
			n, err := strconv.ParseInt(r.Result, 10, 64)
			if err != nil {
				return nil, err
			}
			result[r.Value] = n
		case AGGREGATE_SUM:
			f, err := strconv.ParseFloat(r.Result, 64)
			if err != nil {
				return nil, err
			}
			result[r.Value] = f
		default:
			result[r.Value] = r.Result
		}
	}

	return result, nil
}

// AttributeSetString creates or updates a string attribute value for an entity
func (st *storeImplementation) AttributeSetString(ctx context.Context, entityID string, attributeKey string, attributeValue string) error {
	return st.AttributesSet(ctx, entityID, map[string]string{attributeKey: attributeValue})
}

// AttributeSetInt creates or updates an integer attribute value for an entity
func (st *storeImplementation) AttributeSetInt(ctx context.Context, entityID string, attributeKey string, attributeValue int64) error {
	attributeValueAsString := strconv.FormatInt(attributeValue, 10)
	return st.AttributeSetString(ctx, entityID, attributeKey, attributeValueAsString)
}

// AttributeSetFloat creates or updates a float attribute value for an entity
func (st *storeImplementation) AttributeSetFloat(ctx context.Context, entityID string, attributeKey string, attributeValue float64) error {
	attributeValueAsString := strconv.FormatFloat(attributeValue, 'f', 30, 64)
	return st.AttributeSetString(ctx, entityID, attributeKey, attributeValueAsString)
}

// AttributeGetString retrieves a string attribute value for an entity
func (st *storeImplementation) AttributeGetString(ctx context.Context, entityID string, attributeKey string) (value string, exists bool, err error) {
	attr, err := st.AttributeFind(ctx, entityID, attributeKey)
	if err != nil {
		return "", false, err
	}
	if attr == nil {
		return "", false, nil
	}
	return attr.GetValue(), true, nil
}

// AttributeGetInt retrieves an int64 attribute value for an entity
func (st *storeImplementation) AttributeGetInt(ctx context.Context, entityID string, attributeKey string) (value int64, exists bool, err error) {
	valueStr, exists, err := st.AttributeGetString(ctx, entityID, attributeKey)
	if err != nil || !exists {
		return 0, exists, err
	}
	value, parseErr := strconv.ParseInt(valueStr, 10, 64)
	if parseErr != nil {
		return 0, false, parseErr
	}
	return value, true, nil
}

// AttributeGetFloat retrieves a float64 attribute value for an entity
func (st *storeImplementation) AttributeGetFloat(ctx context.Context, entityID string, attributeKey string) (value float64, exists bool, err error) {
	valueStr, exists, err := st.AttributeGetString(ctx, entityID, attributeKey)
	if err != nil || !exists {
		return 0, exists, err
	}
	value, parseErr := strconv.ParseFloat(valueStr, 64)
	if parseErr != nil {
		return 0, false, parseErr
	}
	return value, true, nil
}

// AttributeCreateWithKeyAndValue creates an attribute with the given key and value for an entity
func (st *storeImplementation) AttributeCreateWithKeyAndValue(ctx context.Context, entityID string, attributeKey string, attributeValue string) (AttributeInterface, error) {
	attr := NewAttribute()
	attr.SetEntityID(entityID)
	attr.SetKey(attributeKey)
	attr.SetValue(attributeValue)
	if err := st.AttributeCreate(ctx, attr); err != nil {
		return attr, err
	}
	return attr, nil
}

// AttributesSet creates or updates multiple attributes for an entity atomically.
// All writes are wrapped in a single database transaction — if any attribute
// fails, the entire operation is rolled back and no partial writes persist.
func (st *storeImplementation) AttributesSet(ctx context.Context, entityID string, attributes map[string]string) error {
	if entityID == "" {
		return errors.New("entity id cannot be empty")
	}
	if err := validateIDLength(entityID, COLUMN_ENTITY_ID); err != nil {
		return err
	}

	// Inside an outer Transaction the bound tx is used directly — the
	// enclosing transaction provides the atomicity.
	if st.txq != nil {
		return st.attributesSetInTx(st.q(), entityID, attributes)
	}
	return st.db.Transaction(func(tx orm.Query) error {
		return st.attributesSetInTx(tx, entityID, attributes)
	})
}

// attributeWriteChunkSize caps keys per lookup and rows per multi-row
// INSERT so each statement's bound parameter count stays under every
// driver's limit — SQLite's historical 999-variable ceiling is the binding
// constraint at 6 columns per inserted row. A variable, not a constant, so
// tests can exercise the multi-chunk path with a handful of rows.
var attributeWriteChunkSize = 100

// pendingAttributeInsert is one buffered attribute row awaiting insert,
// kept with its key/value so a duplicate-key fallback can retry it
// individually.
type pendingAttributeInsert struct {
	key   string
	value string
	row   map[string]any
}

func newPendingAttributeInsert(entityID, key, value, now string) pendingAttributeInsert {
	return pendingAttributeInsert{
		key:   key,
		value: value,
		row: map[string]any{
			COLUMN_ID:              uuid.NewV7().String(),
			COLUMN_ENTITY_ID:       entityID,
			COLUMN_ATTRIBUTE_KEY:   key,
			COLUMN_ATTRIBUTE_VALUE: value,
			COLUMN_CREATED_AT:      now,
			COLUMN_UPDATED_AT:      now,
		},
	}
}

func (st *storeImplementation) attributesSetInTx(tx orm.Query, entityID string, attributes map[string]string) error {
	keys := make([]string, 0, len(attributes))
	for key := range attributes {
		if key == "" {
			return errors.New("attribute key cannot be empty")
		}
		keys = append(keys, key)
	}
	if len(keys) == 0 {
		return nil
	}
	sort.Strings(keys)

	// Chunked lookups resolve every key's existing row without exceeding
	// driver bind-parameter limits. The per-key SELECT this replaces cost a
	// full Prepare+Execute round trip per attribute on remote databases — the
	// dominant RTT multiplier on the durable inbox write path.
	var existingRows []attributeRow
	for start := 0; start < len(keys); start += attributeWriteChunkSize {
		end := min(start+attributeWriteChunkSize, len(keys))
		keyArgs := make([]any, end-start)
		for i, key := range keys[start:end] {
			keyArgs[i] = key
		}

		var chunkRows []attributeRow
		if err := tx.Table(st.attributeTableName).
			Select([]string{COLUMN_ID, COLUMN_ATTRIBUTE_KEY}).
			Where(COLUMN_ENTITY_ID+" = ?", entityID).
			WhereIn(COLUMN_ATTRIBUTE_KEY, keyArgs).
			Get(&chunkRows); err != nil {
			return err
		}
		existingRows = append(existingRows, chunkRows...)
	}
	existing := make(map[string]string, len(existingRows))
	for _, row := range existingRows {
		existing[row.AttributeKey] = row.ID
	}

	now := carbon.Now(carbon.UTC).ToDateTimeString(carbon.UTC)

	var inserts []pendingAttributeInsert
	for _, key := range keys {
		value := attributes[key]
		if id, ok := existing[key]; ok {
			if _, err := tx.Table(st.attributeTableName).
				Where(COLUMN_ID+" = ?", id).
				Update(map[string]any{
					COLUMN_ATTRIBUTE_VALUE: value,
					COLUMN_UPDATED_AT:      now,
				}); err != nil {
				return err
			}
			continue
		}
		inserts = append(inserts, newPendingAttributeInsert(entityID, key, value, now))
	}
	return st.attributeInsertRowsWithFallback(tx, entityID, inserts, now)
}

// attributeInsertRowsWithFallback writes the missing attributes as
// chunked multi-row INSERTs — one statement per chunk instead of one
// per attribute. On a unique-key violation the whole chunk statement
// rolls back to its savepoint and each row retries through the per-key
// insert-or-update path, preserving the find-then-write semantics under
// concurrent writers.
func (st *storeImplementation) attributeInsertRowsWithFallback(tx orm.Query, entityID string, inserts []pendingAttributeInsert, now string) error {
	for start := 0; start < len(inserts); start += attributeWriteChunkSize {
		end := min(start+attributeWriteChunkSize, len(inserts))
		chunk := inserts[start:end]

		batch := make([]map[string]any, len(chunk))
		for i, pending := range chunk {
			batch[i] = pending.row
		}

		if err := tx.SavePoint("sp_attr_insert"); err != nil {
			return err
		}
		err := tx.Table(st.attributeTableName).Create(batch)
		if err == nil {
			continue
		}
		if !isDuplicateKeyError(err) {
			return err
		}
		if rbErr := tx.RollbackTo("sp_attr_insert"); rbErr != nil {
			return rbErr
		}
		for _, pending := range chunk {
			if err := st.attributeInsertWithFallback(tx, entityID, pending.key, pending.value, now); err != nil {
				return err
			}
		}
	}
	return nil
}

func (st *storeImplementation) attributeInsertWithFallback(tx orm.Query, entityID, key, value, now string) error {
	if err := tx.SavePoint("sp_attr_insert"); err != nil {
		return err
	}

	err := tx.Table(st.attributeTableName).Create(map[string]any{
		COLUMN_ID:              uuid.NewV7().String(),
		COLUMN_ENTITY_ID:       entityID,
		COLUMN_ATTRIBUTE_KEY:   key,
		COLUMN_ATTRIBUTE_VALUE: value,
		COLUMN_CREATED_AT:      now,
		COLUMN_UPDATED_AT:      now,
	})
	if err == nil {
		return nil
	}

	// The find-then-insert can miss an existing row — under a concurrent
	// AttributesSet for the same key, or when the in-transaction SELECT is
	// served from a stale snapshot — and the unique (entity_id, attribute_key)
	// key rejects the INSERT. Roll back to the savepoint (required on
	// PostgreSQL where a failed statement aborts the transaction block) and
	// fall back to the update the row was always meant to get.
	if !isDuplicateKeyError(err) {
		return err
	}
	if rbErr := tx.RollbackTo("sp_attr_insert"); rbErr != nil {
		return rbErr
	}
	_, err = tx.Table(st.attributeTableName).
		Where(COLUMN_ENTITY_ID+" = ?", entityID).
		Where(COLUMN_ATTRIBUTE_KEY+" = ?", key).
		Update(map[string]any{
			COLUMN_ATTRIBUTE_VALUE: value,
			COLUMN_UPDATED_AT:      now,
		})
	return err
}

// isDuplicateKeyError reports whether err is a unique-constraint violation
// from any supported driver: MySQL Duplicate entry, SQLite UNIQUE constraint,
// PostgreSQL duplicate key / SQLSTATE 23505.
func isDuplicateKeyError(err error) bool {
	// Walk the unwrap chain: neat >= v0.61.0 wraps driver errors in a
	// redacted error whose message is just "database operation failed",
	// so the driver message must be reached via Unwrap.
	for err != nil {
		msg := err.Error()
		if strings.Contains(msg, "Duplicate entry") ||
			strings.Contains(msg, "UNIQUE constraint") ||
			strings.Contains(msg, "23505") ||
			strings.Contains(msg, "duplicate key") {
			return true
		}
		err = errors.Unwrap(err)
	}
	return false
}
