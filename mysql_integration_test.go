package entitystore

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// TestMySQLAttributeValueMigration verifies the strict-mode MySQL migration
// path against a live server when ENTITYSTORE_TEST_MYSQL_DSN is set. It is
// env-gated because this repository otherwise tests only embedded SQLite.
func TestMySQLAttributeValueMigration(t *testing.T) {
	dsn := os.Getenv("ENTITYSTORE_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("ENTITYSTORE_TEST_MYSQL_DSN not set")
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	entityTable := "es_entity_" + suffix
	attributeTable := "es_attr_" + suffix
	trashTable := attributeTable + "_trash"
	largeDefaultTable := attributeTable + "_large"
	unicodeDefaultTable := attributeTable + "_unicode"
	largeUnicodeDefaultTable := attributeTable + "_unicode_large"
	latinDefaultTable := attributeTable + "_latin"
	t.Cleanup(func() {
		_, _ = db.Exec("DROP TABLE IF EXISTS `" + latinDefaultTable + "`")
		_, _ = db.Exec("DROP TABLE IF EXISTS `" + largeUnicodeDefaultTable + "`")
		_, _ = db.Exec("DROP TABLE IF EXISTS `" + unicodeDefaultTable + "`")
		_, _ = db.Exec("DROP TABLE IF EXISTS `" + largeDefaultTable + "`")
		_, _ = db.Exec("DROP TABLE IF EXISTS `" + trashTable + "`")
		_, _ = db.Exec("DROP TABLE IF EXISTS `" + attributeTable + "`")
		_, _ = db.Exec("DROP TABLE IF EXISTS `" + entityTable + "_trash`")
		_, _ = db.Exec("DROP TABLE IF EXISTS `" + entityTable + "`")
	})

	// Build the pre-fix shape deliberately: both attribute tables use TEXT,
	// with a case-sensitive column collation that differs from the table default.
	legacyAttributeSQL := func(table string, trash bool) string {
		trashColumns := ""
		attributeColumn := "attribute_value text collate utf8mb4_bin not null default ('a\\\\b') comment 'legacy\\\\attribute value',"
		tableOptions := ") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci"
		if trash {
			trashColumns = ", deleted_at datetime not null, deleted_by varchar(40) not null"
			attributeColumn = "attribute_value text,"
			tableOptions = ") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci"
		}
		return "CREATE TABLE `" + table + "` (" +
			"id varchar(40) not null primary key," +
			"entity_id varchar(40) not null," +
			"attribute_key varchar(255) not null," +
			attributeColumn +
			"created_at datetime not null," +
			"updated_at datetime not null" + trashColumns +
			tableOptions
	}
	for _, stmt := range []string{
		legacyAttributeSQL(attributeTable, false),
		legacyAttributeSQL(trashTable, true),
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("create legacy table: %v", err)
		}
	}

	if _, err := db.Exec(
		"insert into `"+attributeTable+"` (id, entity_id, attribute_key, created_at, updated_at) values (?, ?, ?, now(), now())",
		"pre-migration-default", "entity-default", "path",
	); err != nil {
		t.Fatalf("insert pre-migration defaulted attribute: %v", err)
	}
	var preMigrationHex string
	if err := db.QueryRow("select hex(attribute_value) from `" + attributeTable + "` where id = 'pre-migration-default'").Scan(&preMigrationHex); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("delete from `" + attributeTable + "` where id = 'pre-migration-default'"); err != nil {
		t.Fatal(err)
	}

	unicodeDefaultSQL := "CREATE TABLE `" + unicodeDefaultTable + "` (" +
		"id varchar(40) not null primary key," +
		"entity_id varchar(40) not null," +
		"attribute_key varchar(255) not null," +
		"attribute_value text not null default ('あ''')," +
		"created_at datetime not null," +
		"updated_at datetime not null" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci"
	if _, err := db.Exec(unicodeDefaultSQL); err != nil {
		t.Fatalf("create unicode-default legacy table: %v", err)
	}

	largeUnicodeDefault := strings.Repeat("é", 15000)
	largeUnicodeDefaultSQL := strings.Replace(unicodeDefaultSQL, unicodeDefaultTable, largeUnicodeDefaultTable, 1)
	largeUnicodeDefaultSQL = strings.Replace(largeUnicodeDefaultSQL, "default ('あ''')", "default ('"+largeUnicodeDefault+"')", 1)
	if _, err := db.Exec(largeUnicodeDefaultSQL); err != nil {
		t.Fatalf("create large-unicode-default legacy table: %v", err)
	}

	latinDefaultSQL := strings.Replace(unicodeDefaultSQL, unicodeDefaultTable, latinDefaultTable, 1)
	latinDefaultSQL = strings.Replace(latinDefaultSQL, "default ('あ''')", "default ('"+string([]byte{0xe9})+"')", 1)
	if _, err := db.Exec("SET NAMES latin1"); err != nil {
		t.Fatalf("set latin1 creation charset: %v", err)
	}
	if _, err := db.Exec(latinDefaultSQL); err != nil {
		t.Fatalf("create latin-default legacy table: %v", err)
	}
	if _, err := db.Exec("SET NAMES utf8mb4"); err != nil {
		t.Fatalf("restore utf8mb4 creation charset: %v", err)
	}

	// Exercise the migration from session modes that alter SHOW CREATE TABLE
	// quoting and backslash interpretation. ANSI is a composite alias:
	// MySQL reports both the alias and its expanded modes (including
	// ANSI_QUOTES), and setting a mode list that still contains ANSI
	// reintroduces ANSI_QUOTES.
	if _, err := db.Exec("SET SESSION sql_mode = 'STRICT_ALL_TABLES,ANSI,NO_BACKSLASH_ESCAPES'"); err != nil {
		t.Fatalf("set ansi/no-backslash sql_mode: %v", err)
	}
	if _, err := db.Exec("SET SESSION sql_quote_show_create = 0"); err != nil {
		t.Fatalf("disable sql_quote_show_create: %v", err)
	}
	if _, err := db.Exec("SET SESSION character_set_client = sjis, character_set_results = NULL"); err != nil {
		t.Fatalf("set mismatched character sets: %v", err)
	}

	store, err := NewStore(NewStoreOptions{
		DB:                   db,
		EntityTableName:      entityTable,
		AttributeTableName:   attributeTable,
		AutomigrateEnabled:   true,
		RelationshipsEnabled: false,
	})
	if err != nil {
		t.Fatalf("NewStore automigrate: %v", err)
	}
	_ = store

	var initialResults sql.NullString
	if err := db.QueryRow("select @@character_set_results").Scan(&initialResults); err != nil {
		t.Fatal(err)
	}
	if initialResults.Valid {
		t.Fatal("migration did not restore NULL character_set_results")
	}

	largeDefault := strings.Repeat("y", 40*1024)
	largeDefaultSQL := "CREATE TABLE `" + largeDefaultTable + "` (" +
		"id varchar(40) not null primary key," +
		"entity_id varchar(40) not null," +
		"attribute_key varchar(255) not null," +
		"attribute_value text not null default ('" + largeDefault + "')," +
		"created_at datetime not null," +
		"updated_at datetime not null" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci"
	if _, err := db.Exec(largeDefaultSQL); err != nil {
		t.Fatalf("create large-default legacy table: %v", err)
	}
	if err := store.(*storeImplementation).ensureMySQLAttributeValueLongText(largeDefaultTable); err != nil {
		t.Fatalf("large-default migration: %v", err)
	}

	if err := store.(*storeImplementation).ensureMySQLAttributeValueLongText(unicodeDefaultTable); err != nil {
		t.Fatalf("unicode-default migration: %v", err)
	}
	if err := store.(*storeImplementation).ensureMySQLAttributeValueLongText(largeUnicodeDefaultTable); err != nil {
		t.Fatalf("large-unicode-default migration: %v", err)
	}

	if _, err := db.Exec("SET SESSION character_set_client = latin1, collation_connection = latin1_general_cs, character_set_results = binary"); err != nil {
		t.Fatalf("set latin1 migration charsets: %v", err)
	}
	if err := store.(*storeImplementation).ensureMySQLAttributeValueLongText(latinDefaultTable); err != nil {
		t.Fatalf("latin-default migration: %v", err)
	}
	var restoredCollation, restoredResults string
	if err := db.QueryRow("select @@collation_connection, @@character_set_results").Scan(&restoredCollation, &restoredResults); err != nil {
		t.Fatal(err)
	}
	if restoredCollation != "latin1_general_cs" || restoredResults != "binary" {
		t.Fatalf("migration did not restore collation/results: collation=%s results=%s", restoredCollation, restoredResults)
	}

	var sessionMode string
	var quoteShowCreate int
	var sessionResults sql.NullString
	if err := db.QueryRow("select @@sql_mode, @@sql_quote_show_create, @@character_set_results").Scan(&sessionMode, &quoteShowCreate, &sessionResults); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sessionMode, "ANSI") || !strings.Contains(sessionMode, "NO_BACKSLASH_ESCAPES") || quoteShowCreate != 0 || !sessionResults.Valid || sessionResults.String != "binary" {
		t.Fatalf("migration did not restore session settings: sql_mode=%s sql_quote_show_create=%d results=%v", sessionMode, quoteShowCreate, sessionResults)
	}

	for _, table := range []string{attributeTable, trashTable} {
		wantCollation := "utf8mb4_bin"
		wantNullable := "NO"
		wantComment := "legacy\\attribute value"
		if table == trashTable {
			wantCollation = "utf8mb4_0900_ai_ci"
			wantNullable = "YES"
			wantComment = ""
		}
		var dataType, collation, nullable, comment string
		if err := db.QueryRow(
			"select data_type, collation_name, is_nullable, column_comment from information_schema.columns where table_schema = database() and table_name = ? and column_name = ?",
			table, COLUMN_ATTRIBUTE_VALUE,
		).Scan(&dataType, &collation, &nullable, &comment); err != nil {
			t.Fatalf("inspect %s: %v", table, err)
		}
		if !strings.EqualFold(dataType, "longtext") {
			t.Fatalf("%s.%s type = %s, want longtext", table, COLUMN_ATTRIBUTE_VALUE, dataType)
		}
		if !strings.EqualFold(collation, wantCollation) {
			t.Fatalf("%s.%s collation = %s, want %s", table, COLUMN_ATTRIBUTE_VALUE, collation, wantCollation)
		}
		if !strings.EqualFold(nullable, wantNullable) {
			t.Fatalf("%s.%s nullable = %s, want %s", table, COLUMN_ATTRIBUTE_VALUE, nullable, wantNullable)
		}
		if comment != wantComment {
			t.Fatalf("%s.%s comment = %q, want %q", table, COLUMN_ATTRIBUTE_VALUE, comment, wantComment)
		}
	}

	large := strings.Repeat("x", 80*1024)
	if _, err := db.Exec(
		"insert into `"+attributeTable+"` (id, entity_id, attribute_key, attribute_value, created_at, updated_at) values (?, ?, ?, ?, now(), now())",
		"large", "entity", "template", large,
	); err != nil {
		t.Fatalf("insert 80 KiB attribute: %v", err)
	}
	var gotLength int
	if err := db.QueryRow("select length(attribute_value) from `" + attributeTable + "` where id = 'large'").Scan(&gotLength); err != nil {
		t.Fatal(err)
	}
	if gotLength != len(large) {
		t.Fatalf("stored attribute length = %d, want %d", gotLength, len(large))
	}

	// Expression defaults are evaluated using the inserting session's sql_mode,
	// so verify the stored default from a canonical mode after proving the
	// migration itself ran under the hostile modes above.
	if _, err := db.Exec("SET SESSION sql_mode = 'STRICT_ALL_TABLES'"); err != nil {
		t.Fatalf("restore canonical sql_mode: %v", err)
	}
	if _, err := db.Exec(
		"insert into `"+attributeTable+"` (id, entity_id, attribute_key, created_at, updated_at) values (?, ?, ?, now(), now())",
		"defaulted", "entity-default", "path",
	); err != nil {
		t.Fatalf("insert defaulted attribute: %v", err)
	}
	var defaultHex string
	if err := db.QueryRow("select hex(attribute_value) from `" + attributeTable + "` where id = 'defaulted'").Scan(&defaultHex); err != nil {
		t.Fatal(err)
	}
	if defaultHex != "615C62" {
		t.Fatalf("default attribute hex = %s, want 615C62 (one backslash)", defaultHex)
	}

	if _, err := db.Exec(
		"insert into `"+largeDefaultTable+"` (id, entity_id, attribute_key, created_at, updated_at) values (?, ?, ?, now(), now())",
		"large-defaulted", "entity-default", "path",
	); err != nil {
		t.Fatalf("insert large defaulted attribute: %v", err)
	}
	var largeDefaultLength int
	if err := db.QueryRow("select length(attribute_value) from `" + largeDefaultTable + "` where id = 'large-defaulted'").Scan(&largeDefaultLength); err != nil {
		t.Fatal(err)
	}
	if largeDefaultLength != len(largeDefault) {
		t.Fatalf("large default length = %d, want %d", largeDefaultLength, len(largeDefault))
	}

	if _, err := db.Exec(
		"insert into `"+unicodeDefaultTable+"` (id, entity_id, attribute_key, created_at, updated_at) values (?, ?, ?, now(), now())",
		"unicode-defaulted", "entity-default", "path",
	); err != nil {
		t.Fatalf("insert unicode defaulted attribute: %v", err)
	}
	var unicodeDefaultHex string
	if err := db.QueryRow("select hex(attribute_value) from `" + unicodeDefaultTable + "` where id = 'unicode-defaulted'").Scan(&unicodeDefaultHex); err != nil {
		t.Fatal(err)
	}
	if unicodeDefaultHex != "E3818227" {
		t.Fatalf("unicode default hex = %s, want E3818227", unicodeDefaultHex)
	}

	if _, err := db.Exec("SET SESSION character_set_client = utf8mb4, collation_connection = utf8mb4_0900_ai_ci, character_set_results = utf8mb4"); err != nil {
		t.Fatalf("restore utf8mb4 insertion charsets: %v", err)
	}
	for _, tc := range []struct {
		table      string
		wantLength int
	}{
		{largeUnicodeDefaultTable, len(largeUnicodeDefault)},
		{latinDefaultTable, len("é")},
	} {
		if _, err := db.Exec(
			"insert into `"+tc.table+"` (id, entity_id, attribute_key, created_at, updated_at) values (?, ?, ?, now(), now())",
			"charset-defaulted", "entity-default", "path",
		); err != nil {
			t.Fatalf("insert charset defaulted attribute into %s: %v", tc.table, err)
		}
		var gotDefaultLength int
		if err := db.QueryRow("select length(attribute_value) from `" + tc.table + "` where id = 'charset-defaulted'").Scan(&gotDefaultLength); err != nil {
			t.Fatal(err)
		}
		if gotDefaultLength != tc.wantLength {
			t.Fatalf("%s default length = %d, want %d", tc.table, gotDefaultLength, tc.wantLength)
		}
	}

	if _, err := db.Exec(
		"insert into `"+attributeTable+"` (id, entity_id, attribute_key, attribute_value, created_at, updated_at) values (?, ?, ?, ?, now(), now())",
		"case-sensitive", "entity-case", "status", "Ready",
	); err != nil {
		t.Fatalf("insert case-sensitive attribute: %v", err)
	}
	swapped, err := store.AttributeCompareAndSwap(context.Background(), "entity-case", "status", "ready", "changed")
	if err != nil {
		t.Fatalf("compare and swap lowercase expected value: %v", err)
	}
	if swapped {
		t.Fatal("AttributeCompareAndSwap matched different case after migration; column collation was not preserved")
	}

	if err := store.MigrateDown(context.Background()); err != nil {
		t.Fatal(err)
	}
}
