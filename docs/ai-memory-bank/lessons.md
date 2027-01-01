# Lessons Learned

Implementation lessons recorded by AI agents. See `README.md` in this folder for how to use and extend this file.

## Taxonomy Implementation (2026-03-28)

**Status:** Completed and Documented

## Implementation Summary

Successfully implemented entity taxonomy support for entitystore following the dataobject pattern. All tests passing.

## Critical Bugs Fixed During Code Review

### 1. EntityTypes Array Handling (Data Loss Prevention)

**Problem:** Using comma-separated strings to store array data caused data loss when arrays contained empty strings.

**Solution:** Changed to JSON serialization in both `taxonomy_implementation.go` and `taxonomy_trash_implementation.go`:

```go
// Before (data loss issue)
func (o *taxonomyImplementation) EntityTypes() []string {
    typesStr := o.Get(COLUMN_ENTITY_TYPES)
    if typesStr == "" {
        return []string{}
    }
    return strings.Split(typesStr, ",")
}

// After (JSON serialization)
func (o *taxonomyImplementation) EntityTypes() []string {
    typesStr := o.Get(COLUMN_ENTITY_TYPES)
    if typesStr == "" {
        return []string{}
    }
    var types []string
    if err := json.Unmarshal([]byte(typesStr), &types); err != nil {
        return []string{}
    }
    return types
}
```

**Lesson:** Always use JSON serialization for array/slice data in dataobject pattern, never comma-separated strings.

### 2. Referential Integrity Validation

**Problem:** `EntityTaxonomyAssign` didn't validate that referenced entities, taxonomies, and terms actually exist.

**Solution:** Added comprehensive validation:

```go
// Validate entity exists
entity, err := st.EntityFindByID(ctx, entityID)
if err != nil {
    return err
}
if entity == nil {
    return errors.New("entity not found")
}

// Validate taxonomy exists
taxonomy, err := st.TaxonomyFind(ctx, taxonomyID)
if err != nil {
    return err
}
if taxonomy == nil {
    return errors.New("taxonomy not found")
}

// Validate term exists and belongs to the taxonomy
term, err := st.TaxonomyTermFind(ctx, termID)
if err != nil {
    return err
}
if term == nil {
    return errors.New("taxonomy term not found")
}
if term.GetTaxonomyID() != taxonomyID {
    return errors.New("taxonomy term does not belong to the specified taxonomy")
}
```

**Lesson:** Always validate referential integrity before creating relationships/assignments. Don't rely solely on database constraints.

### 3. Cascade Delete Prevention

**Problem:** Deleting taxonomies or terms with dependencies would leave orphaned records.

**Solution:** Added dependency checks before deletion:

```go
// Check for dependent taxonomy terms
termsCount, err := st.TaxonomyTermCount(ctx, TaxonomyTermQuery().
    WithTaxonomyID(taxonomyID))
if err != nil {
    return false, err
}
if termsCount > 0 {
    return false, errors.New("cannot delete taxonomy: it has associated terms")
}

// Check for entity assignments
assignmentsCount, err := st.EntityTaxonomyCount(ctx, EntityTaxonomyQuery().
    WithTaxonomyID(taxonomyID))
if err != nil {
    return false, err
}
if assignmentsCount > 0 {
    return false, errors.New("cannot delete taxonomy: it has associated entity assignments")
}
```

**Lesson:** Implement cascade delete prevention by checking for dependencies before deletion. Provide clear error messages about what's blocking the deletion.

### 4. Slug Conflict Validation in Updates

**Problem:** `TaxonomyUpdate` and `TaxonomyTermUpdate` didn't check for slug conflicts, leading to database constraint violations.

**Solution:** Added duplicate slug checks:

```go
// Check for slug conflicts with other taxonomies
if taxonomy.GetSlug() != "" {
    existing, err := st.TaxonomyFindBySlug(ctx, taxonomy.GetSlug())
    if err != nil {
        return err
    }
    if existing != nil && existing.ID() != taxonomy.ID() {
        return errors.New("taxonomy with this slug already exists")
    }
}
```

**Lesson:** Always validate unique constraints in application code before database operations for better error messages.

### 5. Query Filter Consistency

**Problem:** Count methods didn't apply the same filters as List methods, causing inconsistent behavior.

**Solution:** Added missing filters to all Count methods to match List methods:

```go
// TaxonomyCount now matches TaxonomyList filters
if len(options.IDs) > 0 {
    q = q.Where(goqu.C(COLUMN_ID).In(options.IDs))
}

if options.ID != "" {
    q = q.Where(goqu.C(COLUMN_ID).Eq(options.ID))
}
```

**Lesson:** Count and List methods must support the same filters for consistent API behavior.

## Best Practices Established

### 1. Optional Features Pattern

Taxonomies are disabled by default and only enabled via flag:

```go
type NewStoreOptions struct {
    TaxonomiesEnabled bool
    TaxonomyTableName string
    // ... other options
}
```

**Benefit:** Backward compatibility - existing code continues to work unchanged.

### 2. Dataobject Pattern Consistency

All taxonomy types follow the same pattern as entities and attributes:
- `*_implementation.go` - Type with dataobject.DataObject
- `*_table_create_sql.go` - SQL schema using sb builder
- `store_*.go` - CRUD operations
- `*_trash_implementation.go` - Trash type for soft delete

**Benefit:** Consistent codebase, easier to maintain and extend.

### 3. Comprehensive Validation

Every operation validates:
- Required fields are present
- Referenced entities exist
- No conflicts with existing data
- Dependencies before deletion

**Benefit:** Data integrity and clear error messages.

## Files Created (20 files)

1. `taxonomy_implementation.go`
2. `taxonomy_term_implementation.go`
3. `entity_taxonomy_implementation.go`
4. `taxonomy_trash_implementation.go`
5. `taxonomy_term_trash_implementation.go`
6. `taxonomy_table_create_sql.go`
7. `taxonomy_term_table_create_sql.go`
8. `entity_taxonomy_table_create_sql.go`
9. `taxonomy_trash_table_create_sql.go`
10. `taxonomy_term_trash_table_create_sql.go`
11. `taxonomy_query.go`
12. `store_taxonomies.go`
13. `store_taxonomy_terms.go`
14. `store_entity_taxonomies.go`
15. `store_taxonomies_trash.go`
16. `store_taxonomy_terms_trash.go`

## Files Modified (4 files)

1. `consts.go` - Added taxonomy column constants
2. `interfaces.go` - Added taxonomy interfaces
3. `store_implementation.go` - Added taxonomy tables and flags
4. `new.go` - Added taxonomy options

## Testing Results

✅ All tests passing (`task test` - exit code 0)

## Known Limitations (Not Fixed)

1. **Transaction Support** - Trash/restore operations are not atomic (requires transaction support in store interface)
2. **Slug Collision on Restore** - If slug is taken while item is in trash, restore will fail
3. **Race Condition** - Small window between duplicate check and insert (mitigated by unique index)

## Future Considerations

1. Add transaction support for atomic trash/restore operations
2. Implement slug conflict resolution on restore (e.g., append suffix)
3. Add bulk operations for assigning multiple entities to taxonomies
4. Consider caching for hierarchical tree queries

## Documentation Updated

1. ✅ `docs/proposals/2026-03-28-entity-taxonomy.md` - Updated status to IMPLEMENTED with full implementation details
2. ✅ `README.md` - Added taxonomy feature, setup instructions, usage examples, and method references
3. ✅ Created this lessons learned document

## Key Takeaways

1. **JSON > CSV** - Always use JSON for array serialization in dataobject pattern
2. **Validate Early** - Check referential integrity before creating relationships
3. **Prevent Orphans** - Check dependencies before deletion
4. **Consistent APIs** - Count and List methods must support same filters
5. **User-Friendly Errors** - Validate constraints in code for better error messages
6. **Optional Features** - Use feature flags for backward compatibility
7. **Follow Patterns** - Consistency across codebase makes it maintainable

---

## Fluent Query Refactor (branch feat/fluent-attribute-query)

### 1. Query Interfaces, Not Options Structs

**Problem:** `*QueryOptions` structs couldn't distinguish "field unset" from "field set to an invalid empty value", and every new filter required touching the struct plus every consumer.

**Solution:** All list/count/trash-list methods take fluent query interfaces built by constructors (`EntityQuery()`, `AttributeQuery()`, ...). Each exposes `With*` chainable setters, `Get*` accessors, `Has*` presence flags, and `Validate()`; store methods reject nil queries and call `Validate()`.

**Lesson:** Presence flags are the point — an empty query is valid, but `WithID("")` must fail validation. When adding a filter, add `With`/`Get`/`Has` + a `Validate()` rule, not a struct field.

### 2. Shared Filter Helpers Prevent Count/List Drift

**Problem:** List, Count, and TrashList each re-implemented the same filter chain, so filters added to one silently diverged from the others (the same class of bug as lesson 5 above).

**Solution:** Each domain has one `apply<Domain>Filters(q orm.Query, query)` helper called by all three methods; cross-domain logic lives in `query_filters.go` (`applyTimeRange`, `escapeLike`, `applyLike`).

**Lesson:** Never write per-method filter loops. A new filter goes in exactly one place — the shared helper.

### 3. LIKE Wildcards Need Explicit ESCAPE

**Problem:** Literal `StartsWith`/`EndsWith`/`Contains` filters broke when values contained `%` or `_`, and LIKE escape behavior differs across drivers (MySQL backslash, PostgreSQL standard, SQLite none).

**Solution:** `escapeLike` escapes `\`, `%`, `_`; `applyLike` appends `ESCAPE '\'` explicitly. Raw-pattern filters (`WithAttributeKeyLike`) pass patterns through untouched.

**Lesson:** Always pair escaped literals with an explicit `ESCAPE '\'` clause; never rely on driver defaults.

### 4. Time Bounds as Strings

**Problem:** Needed portable created/updated range filters.

**Solution:** `WithCreatedAtGte/Lte`, `WithUpdatedAtGte/Lte` take `"YYYY-MM-DD HH:MM:SS"` UTC strings and emit inclusive `>=`/`<=` — lexicographic string comparison works because the column format is fixed-width.

**Lesson:** Lexicographic datetime comparison is safe here only because timestamps are stored in a fixed-width UTC format; document that invariant anywhere filters are described.

### 5. Docs Drift Is the Real Cost of Breaking Changes

**Problem:** After the API change, docs still showed `*QueryOptions`, nonexistent methods (`EntityTrashList`, `AttributeDeleteByEntityID`), wrong signatures (`EntityCreateWithType` without ctx), and fictional entity helpers (`entity.GetString`/`SetString`).

**Solution:** Full docs sweep — updated signatures, converted all examples to fluent builders, corrected getter names (`GetID`/`GetKey`/`GetValue`), marked the stale proposal as historical, added `AGENTS.md` and this lessons file.

**Lesson:** After a breaking API change, grep docs for the removed identifiers AND for fictional helpers that were never real — docs rot compounds. `docs/api-reference.md` must mirror `interfaces.go`.

## Mutable Query Builder Inside Transactions (2026-10-25)

**Status:** Fixed

**Problem:** `AttributesSet` documented "update every key in one transaction" but in practice wrote only ~ONE attribute per call under SQLite. Root cause: neat's `orm.Query` is a *mutable* builder — `Table()`, `Where()`, and `Limit()` mutate the receiver and return it. The transaction callback reused a single `tx` for every statement in the loop, so each iteration's WHERE clauses accumulated on top of the previous ones. The first iterated key's find-then-update succeeded; every later key's find matched zero rows (contradictory `attribute_key = k1 AND attribute_key = k2`), fell into the insert path, hit the `UNIQUE (entity_id, attribute_key)` constraint, rolled back to `sp_attr_insert`, and ran a fallback UPDATE that again matched zero rows — all without error. Because map iteration order is random, a different key was "the one that worked" on each run, and freshly seeded tables masked the bug entirely (INSERTs ignore accumulated WHEREs, so all inserts succeed).

**Solution:** `store_attributes.go` now clones the transaction query per statement via `cloneTxQuery` (type-asserts `Clone() orm.Query`, which neat's `*query.Query` implements). `tx` itself is never mutated, so every clone starts from a clean builder bound to the same `*sql.Tx`. `SavePoint`/`RollbackTo` still run on `tx` directly since they carry no builder state. Regression test: `TestStoreAttributesSetUpdatesAllKeys` asserts stored *values* (not just `updated_at`) after a second `AttributesSet` on all keys.

**Lesson:** Any multi-statement loop inside `db.Transaction(func(tx orm.Query) ...)` MUST use a fresh clone per statement — never chain `tx.Table(...).Where(...)` twice on the same tx. When verifying "did the update happen", assert on stored values: `updated_at` bumps even when only one row actually changed.

### Update (2026-10-25, neat v0.58.0)

The root cause was fixed upstream: neat's terminal ops (`Get`, `Create`, `Update`, `Delete`, `First`, aggregates, etc.) now call `resetStatement()` after executing on a transaction-bound query — `wheres`/`selects`/`joins`/`limit`/`offset`/`orders` are cleared per statement (`table`/`model` preserved). The `cloneTxQuery` workaround was removed from `store_attributes.go` and `store_relationships_trash.go`; the regression tests `TestStoreAttributesSetUpdatesAllKeys` and `TestRelationshipTrashRestoreRepeated` remain as guards and now exercise the upstream fix directly. Requires neat ≥ v0.58.0 — do not downgrade.

### AttributeQuery.WithEntityIDs (2026-10-31)

Batch counterpart to `WithEntityID` for killing N+1 attribute loads (e.g. a hub page fetching attrs for ~95 guides). Implemented exactly like `ids`/`attributeKeys` slices: `entityIDs`/`hasEntityIDs` fields, `Get/Has/With` accessors, `Validate` rejects an explicitly-empty slice, `applyAttributeFilters` emits `WhereIn(entity_id, ...)`. When modifying query impl structs, do NOT lose the neighboring `With*` method bodies — an edit that removes a method breaks interface conformance everywhere it's asserted.

## Trash/Restore Round-Trip Fixes (2026-12-17)

### 1. Test Both Directions of a Round-Trip

**Problem:** `EntityRestore` hardcoded `trash.SetType("unknown")` and never read the trash row, so restored entities lost their type, handle, and attributes. `AttributeTrash` was worse: it wrote a stub tombstone (`entity_id=""`, key `"unknown"`) and deleted the original — trashing an attribute was unrecoverable data loss. Every test was green because they only asserted the "delete" half (row gone from the live table); nothing ever read a tombstone back or performed a restore.

**Solution:** Rewrote `AttributeTrash`/`AttributeRestore`/`EntityRestore` to read the source rows and copy every original column (ID, type/key/value, created_at) in both directions, all inside `st.q().Transaction` for atomicity. Restore of a missing trash entry is now an explicit error. Round-trip tests: `store_trash_restore_test.go`.

**Lesson:** For any move/copy + delete pair (trash, archive, migrate), the test must read back the copied data — asserting the source disappeared is a test of `DELETE`, not of your feature.

### 2. StoreInterface Drifted from the Implementation

**Problem:** `EntityRestore`, `AttributeTrash`, `AttributeRestore`, `AttributeDelete`, and `AttributesDeleteByEntityID` existed on the implementation and in `docs/api-reference.md` but not on `StoreInterface`, making them unreachable through the interface — which is part of why the broken restore paths never got exercised.

**Solution:** Added the missing methods to `StoreInterface`. Verified no other implementers exist in the workspace before extending the interface.

**Lesson:** When a feature seems unused/untested, check whether it is even reachable through the interface. Diff exported impl methods against the interface when reviewing API surface.

### 3. Chunk IN Clauses in Batch Prefetches

**Problem:** `prefetchEntityAttributes` issued one `WHERE entity_id IN (...)` with every matched ID; `EntityListByAttribute` has no LIMIT, so large match sets would exceed driver bound-parameter limits (SQLite 999/32766, MySQL 65535).

**Solution:** IDs are now queried in chunks of `prefetchIDChunkSize` (500). The size is a package variable so tests can force the multi-chunk path with a handful of rows (`TestStorePrefetchChunksLargeIDLists`).

**Lesson:** Any `WhereIn` built from query results must be chunked; only caller-supplied small slices may go in unchunked.

### 4. Hydration Helpers Must Not Mutate Caller Maps

**Problem:** `normalizeDateTimeColumns` rewrote the caller's data map in place — a hidden side effect in a hydration helper.

**Solution:** It now copies the map lazily, only when a value actually needs rewriting (the common already-canonical path allocates nothing).

**Lesson:** Functions that transform a map for internal use must copy before writing; mutation of input maps is never part of an implicit contract.

### 5. A Passing Test Is Not Proof of a Behavior

**Problem:** `TestStorePrefetchChunksLargeIDLists` passed against the unchunked code. Chunking is invisible in the result set, so the assertions could not distinguish chunked from unchunked prefetching. A first "mutation" also passed, because it left the loop step unchanged and still ran three overlapping queries.

**Solution:** The test now counts prefetch statements through neat's query log (`db.EnableQueryLog`, `GetQueryLog`) and asserts exactly 3 IN-queries with at most 2 bound IDs each. Verified red by mutating the loop step to a single query.

**Lesson:** For any behavior invisible in results (batching, chunking, query count, transaction boundaries), assert on the observable side effect, and prove the test fails against a deliberately broken implementation before trusting it.

## Remote-MySQL Write-Path Batching (2026-12-29)

### 6. Batch Find-Then-Write Loops Into Lookup + Multi-Row Insert

**Problem:** `attributesSetInTx` ran one SELECT plus a savepointed INSERT-or-UPDATE per attribute key. On remote MySQL every statement costs Prepare+Execute round trips (database/sql does not cache driver statements for one-off Exec/Query calls), so an N-attribute write cost ~3N sequential round trips — the dominant RTT multiplier on noderun's durable inbox path (~60-70 RTTs per hop measured in spike 2026-12-29).

**Solution:** Chunked `WHERE entity_id = ? AND attribute_key IN (...)` lookups resolve all keys without exceeding bind-parameter limits; existing rows UPDATE individually; missing rows INSERT as chunked multi-row `Create([]map[string]any)` (neat supports slice values → multi-row VALUES; Oracle falls back to per-row internally). Chunk size 100 keeps lookup placeholders small and inserted-row bound params under SQLite's 999-variable ceiling at 6 cols/row. A duplicate-key error rolls back to the per-chunk savepoint and retries each row through the original per-key `attributeInsertWithFallback`, preserving concurrent-writer semantics.

**Lesson:** Before adding prepared-statement caching, count the statements: collapsing N find-then-insert loops into ceil(N/chunk) lookups + ceil(N/chunk) inserts removes more RTTs and needs no driver-level caching. neat `Query.Create` accepts `[]map[string]any` for multi-row INSERT — all maps must carry identical keys (map iteration is sorted, so fixed-shape rows are safe).

### 7. Backfill Indexes in MigrateUp, Not Only in Create

**Problem:** `attributeTableCreate` skipped existing tables entirely, so a new index in the Create blueprint would never reach deployed databases.

**Solution:** When the table exists, `ensureAttributeKeyIndex` checks `Schema().GetIndexes` for a single-column index on `attribute_key` and issues `Schema().Table(name, func(bp){ bp.Index(...) })` when absent — neat compiles that to `ALTER TABLE ADD INDEX` (MySQL) or `CREATE INDEX` (SQLite/Postgres). If creation fails, the check runs once more before returning the error because another application instance may have won the automigration race and created the same index.

**Lesson:** Any index/column addition for existing deployments needs an explicit ensure step in MigrateUp; the `HasTable → Create` pattern alone only covers fresh installs. Ensure steps that run in every application instance must also be race-tolerant: check-then-create is not atomic across concurrent startups. TEXT columns cannot be indexed on MySQL without a prefix length — index the selective VARCHAR key and let the value predicate filter the narrowed rows.

### MySQL Attribute Value Capacity (2026-12-31)

**Problem:** MySQL `TEXT` rejects attribute values over 64 KiB in strict mode, and existing tables are not fixed by only changing the create-table definition.

**Solution:** Create `attribute_value` as `LONGTEXT` and, during automigration of pre-existing MySQL tables, inspect the column and issue a fluent `LongText(...).Change()` alteration. Gate the alteration to MySQL-compatible drivers because SQLite cannot alter column types in place and PostgreSQL `text` is already unbounded.

**Lesson:** Store-schema fixes must cover both fresh tables and idempotent migration of existing tables, with driver-specific DDL gated at the constructor boundary.

### Update (2027-01-01): Preserve MySQL Column Attributes During Type Widening

**Problem:** MySQL `ALTER TABLE ... MODIFY` replaces the whole column definition. Widening `attribute_value` with only `LONGTEXT` resets an explicit column collation, nullability, default, and comment to table defaults; collation changes can alter comparison behavior such as `AttributeCompareAndSwap`.

**Solution:** Read the canonical column definition from `SHOW CREATE TABLE` on a pinned connection normalized away from `ANSI_QUOTES` and `NO_BACKSLASH_ESCAPES`; use a UTF-8 client/connection charset with binary results so charset-introduced literal bytes survive the round trip. Replace only the data-type token with `longtext`; preserve escape-free and Unicode literals as captured, but rewrite simple defaults whose decoded value contains a backslash as hexadecimal literals. Restore SQL modes, quoting, result charset (including SQL `NULL`), and connection collation before returning the connection to the caller pool. Regression coverage verifies metadata, large ASCII/Unicode defaults, Latin-1 bytes, quoted UTF-8 defaults, session restoration, and case-sensitive compare-and-swap behavior.

**Lesson:** Never rewrite a MySQL column definition from a subset of inspected attributes when a full canonical definition is available; `MODIFY` is destructive to omitted attributes.

### Update (2027-01-01): Remove Composite ANSI Mode When Canonicalizing SHOW CREATE

**Problem:** MySQL reports the composite `ANSI` SQL mode alongside its expansion. Removing only `ANSI_QUOTES` left `ANSI` in the temporary mode list, and setting that list made MySQL re-expand `ANSI` and re-enable `ANSI_QUOTES`; `SHOW CREATE TABLE` still emitted double-quoted identifiers, so the column parser failed.

**Solution:** Remove both `ANSI` and `ANSI_QUOTES` (plus `NO_BACKSLASH_ESCAPES`) from the temporary mode while preserving the original string for restoration. The MySQL integration test now runs the migration from `STRICT_ALL_TABLES,ANSI,NO_BACKSLASH_ESCAPES` and was verified red against the old canonicalization.

**Lesson:** When normalizing MySQL `sql_mode`, treat composite aliases as modes that re-expand on `SET`; removing one expanded component is insufficient while its alias remains.
