package entitystore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"reflect"
	"strings"

	"github.com/dracory/neat"
	"github.com/dracory/neat/contracts/database/orm"
	contractsschema "github.com/dracory/neat/contracts/database/schema"
)

// storeImplementation implements StoreInterface
type storeImplementation struct {
	entityTableName            string
	attributeTableName         string
	entityTrashTableName       string
	attributeTrashTableName    string
	relationshipTableName      string
	relationshipTrashTableName string
	relationshipsEnabled       bool
	taxonomyTableName          string
	taxonomyTrashTableName     string
	taxonomyTermTableName      string
	taxonomyTermTrashTableName string
	entityTaxonomyTableName    string
	taxonomiesEnabled          bool
	db                         *neat.Database
	sqlDB                      *sql.DB
	mysqlBackend               bool
	txq                        orm.Query // non-nil inside Transaction: all statements route to the bound tx
	automigrateEnabled         bool
	debugEnabled               bool
	logger                     *slog.Logger
}

// q returns the query root for store statements: the bound transaction
// query when inside Transaction, otherwise a fresh query on the database.
func (st *storeImplementation) q() orm.Query {
	if st.txq != nil {
		return st.txq
	}
	return st.db.Query()
}

// Transaction runs txFunc with a store whose statements all execute inside
// a single database transaction; the transaction rolls back if txFunc
// returns an error. Nested Transaction calls are rejected.
func (st *storeImplementation) Transaction(ctx context.Context, txFunc func(StoreInterface) error) error {
	if st.txq != nil {
		return errors.New("nested transactions are not supported")
	}
	return st.db.Transaction(func(tx orm.Query) error {
		txStore := *st
		txStore.txq = tx
		return txFunc(&txStore)
	})
}

// StoreOption options for the vault store
type StoreOption func(*storeImplementation)

// MigrateUp creates the entity store tables
func (st *storeImplementation) MigrateUp(ctx context.Context, tx ...*sql.Tx) error {
	if err := st.entityTableCreate(); err != nil {
		return err
	}
	if err := st.attributeTableCreate(); err != nil {
		return err
	}
	if err := st.entityTrashTableCreate(); err != nil {
		return err
	}
	if err := st.attributeTrashTableCreate(); err != nil {
		return err
	}
	if st.relationshipsEnabled {
		if err := st.relationshipTableCreate(); err != nil {
			return err
		}
		if err := st.relationshipTrashTableCreate(); err != nil {
			return err
		}
	}
	if st.taxonomiesEnabled {
		if err := st.taxonomyTableCreate(); err != nil {
			return err
		}
		if err := st.taxonomyTermTableCreate(); err != nil {
			return err
		}
		if err := st.entityTaxonomyTableCreate(); err != nil {
			return err
		}
		if err := st.taxonomyTrashTableCreate(); err != nil {
			return err
		}
		if err := st.taxonomyTermTrashTableCreate(); err != nil {
			return err
		}
	}
	return nil
}

// MigrateDown drops the entity store tables
func (st *storeImplementation) MigrateDown(ctx context.Context, tx ...*sql.Tx) error {
	if st.taxonomiesEnabled {
		_ = st.db.Schema().DropIfExists(st.entityTaxonomyTableName)
		_ = st.db.Schema().DropIfExists(st.taxonomyTermTableName)
		_ = st.db.Schema().DropIfExists(st.taxonomyTermTrashTableName)
		_ = st.db.Schema().DropIfExists(st.taxonomyTableName)
		_ = st.db.Schema().DropIfExists(st.taxonomyTrashTableName)
	}
	if st.relationshipsEnabled {
		_ = st.db.Schema().DropIfExists(st.relationshipTableName)
		_ = st.db.Schema().DropIfExists(st.relationshipTrashTableName)
	}
	_ = st.db.Schema().DropIfExists(st.attributeTrashTableName)
	_ = st.db.Schema().DropIfExists(st.attributeTableName)
	_ = st.db.Schema().DropIfExists(st.entityTrashTableName)
	_ = st.db.Schema().DropIfExists(st.entityTableName)
	return nil
}

// EnableDebug - enables the debug option
func (st *storeImplementation) EnableDebug(debug bool) {
	st.debugEnabled = debug
	if debug {
		st.db.EnableDebug()
		st.logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	} else {
		st.db.DisableDebug()
		st.logger = slog.New(slog.NewTextHandler(os.Stdout, nil))
	}
}

func (st *storeImplementation) GetAttributeTableName() string {
	return st.attributeTableName
}

func (st *storeImplementation) GetAttributeTrashTableName() string {
	return st.attributeTrashTableName
}

func (st *storeImplementation) GetDB() *sql.DB {
	db, _ := st.db.DB()
	return db
}

func (st *storeImplementation) GetDebug() bool {
	return st.debugEnabled
}

func (st *storeImplementation) GetEntityTableName() string {
	return st.entityTableName
}

func (st *storeImplementation) GetEntityTrashTableName() string {
	return st.entityTrashTableName
}

func (st *storeImplementation) GetRelationshipTableName() string {
	return st.relationshipTableName
}

func (st *storeImplementation) GetRelationshipTrashTableName() string {
	return st.relationshipTrashTableName
}

func (st *storeImplementation) GetTaxonomyTableName() string {
	return st.taxonomyTableName
}

func (st *storeImplementation) GetTaxonomyTrashTableName() string {
	return st.taxonomyTrashTableName
}

func (st *storeImplementation) GetTaxonomyTermTableName() string {
	return st.taxonomyTermTableName
}

func (st *storeImplementation) GetTaxonomyTermTrashTableName() string {
	return st.taxonomyTermTrashTableName
}

func (st *storeImplementation) GetEntityTaxonomyTableName() string {
	return st.entityTaxonomyTableName
}

func (st *storeImplementation) entityTableCreate() error {
	if st.db.Schema().HasTable(st.entityTableName) {
		return nil
	}
	return st.db.Schema().Create(st.entityTableName, func(table contractsschema.Blueprint) {
		table.String(COLUMN_ID, ID_COLUMN_LENGTH)
		table.Primary(COLUMN_ID)
		table.String(COLUMN_ENTITY_TYPE, 40)
		table.String(COLUMN_ENTITY_HANDLE, 60)
		table.DateTime(COLUMN_CREATED_AT)
		table.DateTime(COLUMN_UPDATED_AT)
		table.Index(COLUMN_ENTITY_TYPE)
		table.Index(COLUMN_ENTITY_HANDLE)
	})
}

func (st *storeImplementation) attributeTableCreate() error {
	if st.db.Schema().HasTable(st.attributeTableName) {
		if err := st.ensureMySQLAttributeValueLongText(st.attributeTableName); err != nil {
			return err
		}
		return st.ensureAttributeKeyIndex(st.attributeTableName)
	}
	return st.db.Schema().Create(st.attributeTableName, func(table contractsschema.Blueprint) {
		table.String(COLUMN_ID, ID_COLUMN_LENGTH)
		table.Primary(COLUMN_ID)
		table.String(COLUMN_ENTITY_ID, ID_COLUMN_LENGTH)
		table.String(COLUMN_ATTRIBUTE_KEY, 255)
		table.LongText(COLUMN_ATTRIBUTE_VALUE)
		table.DateTime(COLUMN_CREATED_AT)
		table.DateTime(COLUMN_UPDATED_AT)
		table.Index(COLUMN_ENTITY_ID)
		table.Index(COLUMN_ATTRIBUTE_KEY)
		table.Unique(COLUMN_ENTITY_ID, COLUMN_ATTRIBUTE_KEY)
	})
}

// sqlDBIsMySQL reports whether an already-open handle uses a MySQL-compatible
// driver. NewStore receives only the handle, not the original DSN, so driver
// detection has to happen at the construction boundary.
func sqlDBIsMySQL(sqlDB *sql.DB) bool {
	if sqlDB == nil || sqlDB.Driver() == nil {
		return false
	}
	name := strings.ToLower(reflect.TypeOf(sqlDB.Driver()).String())
	return strings.Contains(name, "mysql") || strings.Contains(name, "maria")
}

// ensureMySQLAttributeValueLongText widens attribute values on pre-existing
// MySQL tables. MySQL TEXT rejects values over 64 KiB in strict mode; workflow
// node settings can legitimately exceed that. Other backends already map TEXT
// to an unbounded or large-equivalent type, and SQLite cannot alter column
// types in place, so the migration is intentionally MySQL-only.
func (st *storeImplementation) ensureMySQLAttributeValueLongText(tableName string) error {
	if !st.mysqlBackend {
		return nil
	}

	var typeName string
	err := st.sqlDB.QueryRow(
		`SELECT DATA_TYPE
		 FROM information_schema.COLUMNS
		 WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?`,
		tableName,
		COLUMN_ATTRIBUTE_VALUE,
	).Scan(&typeName)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("attribute table %q is missing column %q", tableName, COLUMN_ATTRIBUTE_VALUE)
	}
	if err != nil {
		return err
	}
	if strings.EqualFold(typeName, "longtext") {
		return nil
	}

	return withMySQLCanonicalShowCreateSession(st.sqlDB, func(conn *sql.Conn) error {
		var showTableName, createTable string
		if err := conn.QueryRowContext(context.Background(), "show create table "+mysqlIdentifier(tableName)).Scan(&showTableName, &createTable); err != nil {
			return err
		}
		columnDefinition, err := mysqlColumnDefinition(createTable, COLUMN_ATTRIBUTE_VALUE)
		if err != nil {
			return err
		}
		typeEnd := strings.IndexAny(columnDefinition, " \t\r\n")
		if typeEnd == -1 {
			typeEnd = len(columnDefinition)
		}
		if typeEnd == 0 {
			return fmt.Errorf("attribute table %q has malformed column definition %q", tableName, columnDefinition)
		}
		if !strings.EqualFold(columnDefinition[:typeEnd], typeName) {
			return fmt.Errorf("attribute table %q column type changed during inspection", tableName)
		}
		columnDefinition = mysqlHexEncodeStringDefault("longtext" + columnDefinition[typeEnd:])

		_, err = conn.ExecContext(context.Background(), "alter table "+mysqlIdentifier(tableName)+" modify "+mysqlIdentifier(COLUMN_ATTRIBUTE_VALUE)+" "+columnDefinition)
		return err
	})
}

// withMySQLCanonicalShowCreateSession pins one connection and normalizes the
// session options that change SHOW CREATE TABLE serialization. Settings are
// restored before the connection returns to the pool.
func withMySQLCanonicalShowCreateSession(sqlDB *sql.DB, fn func(*sql.Conn) error) (err error) {
	conn, err := sqlDB.Conn(context.Background())
	if err != nil {
		return err
	}
	defer conn.Close()

	var sqlMode, clientCharset, connectionCharset, collationConnection string
	var resultsCharset sql.NullString
	var quoteShowCreate int
	if err = conn.QueryRowContext(context.Background(), "select @@sql_mode, @@sql_quote_show_create, @@character_set_client, @@character_set_connection, @@collation_connection, @@character_set_results").Scan(&sqlMode, &quoteShowCreate, &clientCharset, &connectionCharset, &collationConnection, &resultsCharset); err != nil {
		return err
	}
	canonicalMode := mysqlModeWithout(sqlMode, "ANSI", "ANSI_QUOTES", "NO_BACKSLASH_ESCAPES")
	modeChanged := canonicalMode != sqlMode
	quoteChanged := quoteShowCreate != 1
	charsetChanged := clientCharset != "utf8mb4" || connectionCharset != "utf8mb4" || !resultsCharset.Valid || resultsCharset.String != "binary"

	if modeChanged {
		if !isMySQLModeList(canonicalMode) || !isMySQLModeList(sqlMode) {
			return fmt.Errorf("unsupported mysql sql_mode %q", sqlMode)
		}
		if _, err = conn.ExecContext(context.Background(), "set session sql_mode = '"+canonicalMode+"'"); err != nil {
			return err
		}
	}
	if quoteChanged {
		if _, err = conn.ExecContext(context.Background(), "set session sql_quote_show_create = 1"); err != nil {
			return err
		}
	}
	if charsetChanged {
		if _, err = conn.ExecContext(context.Background(), "set session character_set_client = utf8mb4, character_set_connection = utf8mb4, character_set_results = binary"); err != nil {
			return err
		}
	}

	defer func() {
		var restoreErr error
		if charsetChanged {
			if !isMySQLCharsetName(clientCharset) || !isMySQLCharsetName(collationConnection) || (resultsCharset.Valid && !isMySQLCharsetName(resultsCharset.String)) {
				if err == nil {
					err = fmt.Errorf("unsupported mysql character set or collation")
				}
				return
			}
			restoreResults := "NULL"
			if resultsCharset.Valid {
				restoreResults = resultsCharset.String
			}
			_, restoreErr = conn.ExecContext(context.Background(), fmt.Sprintf("set session character_set_client = %s, collation_connection = %s, character_set_results = %s", clientCharset, collationConnection, restoreResults))
		}
		if quoteChanged {
			if _, err := conn.ExecContext(context.Background(), fmt.Sprintf("set session sql_quote_show_create = %d", quoteShowCreate)); restoreErr == nil {
				restoreErr = err
			}
		}
		if modeChanged {
			if _, modeErr := conn.ExecContext(context.Background(), "set session sql_mode = '"+sqlMode+"'"); restoreErr == nil {
				restoreErr = modeErr
			}
		}
		if err == nil {
			err = restoreErr
		}
	}()

	return fn(conn)
}

func isMySQLCharsetName(value string) bool {
	for _, c := range value {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' {
			continue
		}
		return false
	}
	return value != ""
}

func mysqlModeWithout(mode string, removed ...string) string {
	parts := strings.Split(mode, ",")
	kept := parts[:0]
	for _, part := range parts {
		part = strings.TrimSpace(part)
		skip := false
		for _, remove := range removed {
			if strings.EqualFold(part, remove) {
				skip = true
				break
			}
		}
		if !skip {
			kept = append(kept, part)
		}
	}
	return strings.Join(kept, ",")
}

func isMySQLModeList(value string) bool {
	for _, c := range value {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == ',' {
			continue
		}
		return false
	}
	return true
}

// mysqlHexEncodeStringDefault rewrites simple string-literal expression
// defaults as hexadecimal literals. Replaying SHOW CREATE TABLE text can
// double-decode backslash escapes inside expression defaults, while a hex
// literal carries the already-decoded bytes without relying on sql_mode.
func mysqlHexEncodeStringDefault(definition string) string {
	marker := " DEFAULT ("
	start := strings.Index(strings.ToUpper(definition), marker)
	if start == -1 {
		return definition
	}
	pos := start + len(marker)
	charset := "utf8mb4"
	if pos < len(definition) && definition[pos] == '_' {
		end := pos + 1
		for end < len(definition) && ((definition[end] >= 'a' && definition[end] <= 'z') || (definition[end] >= '0' && definition[end] <= '9') || definition[end] == '_') {
			end++
		}
		if end == pos+1 || end >= len(definition) || definition[end] != 39 {
			return definition
		}
		charset = definition[pos+1 : end]
		pos = end
	}
	if pos >= len(definition) || definition[pos] != 39 {
		return definition
	}
	pos++
	var decoded []byte
	closed := false
	for pos < len(definition) {
		c := definition[pos]
		if c == 39 {
			if pos+1 < len(definition) && definition[pos+1] == 39 {
				decoded = append(decoded, byte(39))
				pos += 2
				continue
			}
			pos++
			closed = true
			break
		}
		if c == 92 && pos+1 < len(definition) {
			pos++
			switch definition[pos] {
			case '0':
				decoded = append(decoded, 0)
			case 'n':
				decoded = append(decoded, byte(10))
			case 'r':
				decoded = append(decoded, byte(13))
			case 't':
				decoded = append(decoded, byte(9))
			case 'b':
				decoded = append(decoded, byte(8))
			case 'Z':
				decoded = append(decoded, 26)
			default:
				decoded = append(decoded, definition[pos])
			}
			pos++
			continue
		}
		decoded = append(decoded, c)
		pos++
	}
	if !closed || pos >= len(definition) || definition[pos] != ')' {
		return definition
	}
	needsHex := false
	for _, c := range decoded {
		if c == 92 {
			needsHex = true
			break
		}
	}
	if !needsHex {
		return definition
	}
	end := pos + 1
	replacement := " DEFAULT (CONVERT(X'" + fmt.Sprintf("%x", decoded) + "' USING " + charset + "))"
	return definition[:start] + replacement + definition[end:]
}

// mysqlColumnDefinition extracts one column definition from SHOW CREATE TABLE.
// Reusing MySQL's canonical definition preserves collation, character set,
// nullability, defaults, comments, and any other supported attributes exactly;
// replacing only the type token avoids resetting them to table defaults.
func mysqlColumnDefinition(createTable, columnName string) (string, error) {
	quotedName := "`" + strings.ReplaceAll(columnName, "`", "``") + "`"
	for _, line := range strings.Split(createTable, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, quotedName+" ") {
			continue
		}
		definition := strings.TrimSpace(strings.TrimPrefix(line, quotedName))
		return strings.TrimSuffix(definition, ","), nil
	}
	return "", fmt.Errorf("column %q not found in SHOW CREATE TABLE output", columnName)
}

func mysqlIdentifier(identifier string) string {
	parts := strings.Split(identifier, ".")
	for i, part := range parts {
		parts[i] = "`" + strings.ReplaceAll(part, "`", "``") + "`"
	}
	return strings.Join(parts, ".")
}

// ensureAttributeKeyIndex adds the attribute_key lookup index to
// attribute tables created before the index existed. attribute_value is
// deliberately not indexed: it is a TEXT column, which MySQL refuses to
// index without a prefix length, and the key index already narrows
// attribute-filtered queries to a handful of rows.
func (st *storeImplementation) ensureAttributeKeyIndex(tableName string) error {
	indexed, err := st.hasAttributeKeyIndex(tableName)
	if err != nil {
		return err
	}
	if indexed {
		return nil
	}

	createErr := st.db.Schema().Table(tableName, func(table contractsschema.Blueprint) {
		table.Index(COLUMN_ATTRIBUTE_KEY)
	})
	if createErr == nil {
		return nil
	}

	// Automigration commonly runs in every application instance at startup.
	// Another instance may have created the index between the check above and
	// this create, so treat the migration as successful when the desired index
	// is present after the create error.
	indexed, recheckErr := st.hasAttributeKeyIndex(tableName)
	if recheckErr == nil && indexed {
		return nil
	}
	return createErr
}

func (st *storeImplementation) hasAttributeKeyIndex(tableName string) (bool, error) {
	indexes, err := st.db.Schema().GetIndexes(tableName)
	if err != nil {
		return false, err
	}
	for _, index := range indexes {
		if len(index.Columns) == 1 && strings.EqualFold(index.Columns[0], COLUMN_ATTRIBUTE_KEY) {
			return true, nil
		}
	}
	return false, nil
}

func (st *storeImplementation) entityTrashTableCreate() error {
	if st.db.Schema().HasTable(st.entityTrashTableName) {
		return nil
	}
	return st.db.Schema().Create(st.entityTrashTableName, func(table contractsschema.Blueprint) {
		table.String(COLUMN_ID, ID_COLUMN_LENGTH)
		table.Primary(COLUMN_ID)
		table.String(COLUMN_ENTITY_TYPE, 40)
		table.String(COLUMN_ENTITY_HANDLE, 60)
		table.DateTime(COLUMN_CREATED_AT)
		table.DateTime(COLUMN_UPDATED_AT)
		table.DateTime(COLUMN_DELETED_AT)
		table.String(COLUMN_DELETED_BY, ID_COLUMN_LENGTH)
		table.Index(COLUMN_ENTITY_TYPE)
		table.Index(COLUMN_ENTITY_HANDLE)
	})
}

func (st *storeImplementation) attributeTrashTableCreate() error {
	if st.db.Schema().HasTable(st.attributeTrashTableName) {
		if err := st.ensureMySQLAttributeValueLongText(st.attributeTrashTableName); err != nil {
			return err
		}
		return st.ensureAttributeKeyIndex(st.attributeTrashTableName)
	}
	return st.db.Schema().Create(st.attributeTrashTableName, func(table contractsschema.Blueprint) {
		table.String(COLUMN_ID, ID_COLUMN_LENGTH)
		table.Primary(COLUMN_ID)
		table.String(COLUMN_ENTITY_ID, ID_COLUMN_LENGTH)
		table.String(COLUMN_ATTRIBUTE_KEY, 255)
		table.LongText(COLUMN_ATTRIBUTE_VALUE)
		table.DateTime(COLUMN_CREATED_AT)
		table.DateTime(COLUMN_UPDATED_AT)
		table.DateTime(COLUMN_DELETED_AT)
		table.String(COLUMN_DELETED_BY, ID_COLUMN_LENGTH)
		table.Index(COLUMN_ENTITY_ID)
		table.Index(COLUMN_ATTRIBUTE_KEY)
		table.Unique(COLUMN_ENTITY_ID, COLUMN_ATTRIBUTE_KEY)
	})
}

func (st *storeImplementation) relationshipTableCreate() error {
	if st.db.Schema().HasTable(st.relationshipTableName) {
		return nil
	}
	return st.db.Schema().Create(st.relationshipTableName, func(table contractsschema.Blueprint) {
		table.String(COLUMN_ID, ID_COLUMN_LENGTH)
		table.Primary(COLUMN_ID)
		table.String(COLUMN_ENTITY_ID, ID_COLUMN_LENGTH)
		table.String(COLUMN_RELATED_ENTITY_ID, ID_COLUMN_LENGTH)
		table.String(COLUMN_RELATIONSHIP_TYPE, 50)
		table.String(COLUMN_PARENT_ID, ID_COLUMN_LENGTH).Nullable()
		table.Integer(COLUMN_SEQUENCE)
		table.Text(COLUMN_METADATA).Nullable()
		table.DateTime(COLUMN_CREATED_AT)
		table.Index(COLUMN_ENTITY_ID)
		table.Index(COLUMN_RELATED_ENTITY_ID)
		table.Index(COLUMN_RELATIONSHIP_TYPE)
		table.Unique(COLUMN_ENTITY_ID, COLUMN_RELATED_ENTITY_ID, COLUMN_RELATIONSHIP_TYPE)
	})
}

func (st *storeImplementation) relationshipTrashTableCreate() error {
	if st.db.Schema().HasTable(st.relationshipTrashTableName) {
		return nil
	}
	return st.db.Schema().Create(st.relationshipTrashTableName, func(table contractsschema.Blueprint) {
		table.String(COLUMN_ID, ID_COLUMN_LENGTH)
		table.Primary(COLUMN_ID)
		table.String(COLUMN_ENTITY_ID, ID_COLUMN_LENGTH)
		table.String(COLUMN_RELATED_ENTITY_ID, ID_COLUMN_LENGTH)
		table.String(COLUMN_RELATIONSHIP_TYPE, 50)
		table.String(COLUMN_PARENT_ID, ID_COLUMN_LENGTH).Nullable()
		table.Integer(COLUMN_SEQUENCE)
		table.Text(COLUMN_METADATA).Nullable()
		table.DateTime(COLUMN_CREATED_AT)
		table.DateTime(COLUMN_DELETED_AT)
		table.String(COLUMN_DELETED_BY, ID_COLUMN_LENGTH)
		table.Index(COLUMN_ENTITY_ID)
		table.Index(COLUMN_RELATED_ENTITY_ID)
		table.Index(COLUMN_RELATIONSHIP_TYPE)
		table.Unique(COLUMN_ENTITY_ID, COLUMN_RELATED_ENTITY_ID, COLUMN_RELATIONSHIP_TYPE)
	})
}

func (st *storeImplementation) taxonomyTableCreate() error {
	if st.db.Schema().HasTable(st.taxonomyTableName) {
		return nil
	}
	return st.db.Schema().Create(st.taxonomyTableName, func(table contractsschema.Blueprint) {
		table.String(COLUMN_ID, ID_COLUMN_LENGTH)
		table.Primary(COLUMN_ID)
		table.String(COLUMN_NAME, 255)
		table.String(COLUMN_SLUG, 255)
		table.Unique(COLUMN_SLUG)
		table.Text(COLUMN_DESCRIPTION).Nullable()
		table.String(COLUMN_PARENT_ID, ID_COLUMN_LENGTH).Nullable()
		table.Text(COLUMN_ENTITY_TYPES).Nullable()
		table.DateTime(COLUMN_CREATED_AT)
		table.DateTime(COLUMN_UPDATED_AT)
	})
}

func (st *storeImplementation) taxonomyTrashTableCreate() error {
	if st.db.Schema().HasTable(st.taxonomyTrashTableName) {
		return nil
	}
	return st.db.Schema().Create(st.taxonomyTrashTableName, func(table contractsschema.Blueprint) {
		table.String(COLUMN_ID, ID_COLUMN_LENGTH)
		table.Primary(COLUMN_ID)
		table.String(COLUMN_NAME, 255)
		table.String(COLUMN_SLUG, 255)
		table.Unique(COLUMN_SLUG)
		table.Text(COLUMN_DESCRIPTION).Nullable()
		table.String(COLUMN_PARENT_ID, ID_COLUMN_LENGTH).Nullable()
		table.Text(COLUMN_ENTITY_TYPES).Nullable()
		table.DateTime(COLUMN_CREATED_AT)
		table.DateTime(COLUMN_UPDATED_AT)
		table.DateTime(COLUMN_DELETED_AT)
		table.String(COLUMN_DELETED_BY, ID_COLUMN_LENGTH)
	})
}

func (st *storeImplementation) taxonomyTermTableCreate() error {
	if st.db.Schema().HasTable(st.taxonomyTermTableName) {
		return nil
	}
	return st.db.Schema().Create(st.taxonomyTermTableName, func(table contractsschema.Blueprint) {
		table.String(COLUMN_ID, ID_COLUMN_LENGTH)
		table.Primary(COLUMN_ID)
		table.String(COLUMN_TAXONOMY_ID, ID_COLUMN_LENGTH)
		table.String(COLUMN_NAME, 255)
		table.String(COLUMN_SLUG, 255)
		table.String(COLUMN_PARENT_ID, ID_COLUMN_LENGTH).Nullable()
		table.Integer(COLUMN_SORT_ORDER)
		table.DateTime(COLUMN_CREATED_AT)
		table.DateTime(COLUMN_UPDATED_AT)
		table.Index(COLUMN_TAXONOMY_ID)
		table.Index(COLUMN_PARENT_ID)
		table.Unique(COLUMN_TAXONOMY_ID, COLUMN_SLUG)
	})
}

func (st *storeImplementation) taxonomyTermTrashTableCreate() error {
	if st.db.Schema().HasTable(st.taxonomyTermTrashTableName) {
		return nil
	}
	return st.db.Schema().Create(st.taxonomyTermTrashTableName, func(table contractsschema.Blueprint) {
		table.String(COLUMN_ID, ID_COLUMN_LENGTH)
		table.Primary(COLUMN_ID)
		table.String(COLUMN_TAXONOMY_ID, ID_COLUMN_LENGTH)
		table.String(COLUMN_NAME, 255)
		table.String(COLUMN_SLUG, 255)
		table.String(COLUMN_PARENT_ID, ID_COLUMN_LENGTH).Nullable()
		table.Integer(COLUMN_SORT_ORDER)
		table.DateTime(COLUMN_CREATED_AT)
		table.DateTime(COLUMN_UPDATED_AT)
		table.DateTime(COLUMN_DELETED_AT)
		table.String(COLUMN_DELETED_BY, ID_COLUMN_LENGTH)
		table.Index(COLUMN_TAXONOMY_ID)
		table.Index(COLUMN_PARENT_ID)
		table.Unique(COLUMN_TAXONOMY_ID, COLUMN_SLUG)
	})
}

func (st *storeImplementation) entityTaxonomyTableCreate() error {
	if st.db.Schema().HasTable(st.entityTaxonomyTableName) {
		return nil
	}
	return st.db.Schema().Create(st.entityTaxonomyTableName, func(table contractsschema.Blueprint) {
		table.String(COLUMN_ID, ID_COLUMN_LENGTH)
		table.Primary(COLUMN_ID)
		table.String(COLUMN_ENTITY_ID, ID_COLUMN_LENGTH)
		table.String(COLUMN_TAXONOMY_ID, ID_COLUMN_LENGTH)
		table.String(COLUMN_TERM_ID, ID_COLUMN_LENGTH)
		table.DateTime(COLUMN_CREATED_AT)
		table.Index(COLUMN_ENTITY_ID)
		table.Index(COLUMN_TAXONOMY_ID)
		table.Index(COLUMN_TERM_ID)
		table.Unique(COLUMN_ENTITY_ID, COLUMN_TAXONOMY_ID, COLUMN_TERM_ID)
	})
}
