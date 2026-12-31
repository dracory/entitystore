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

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	entityTable := "es_entity_" + suffix
	attributeTable := "es_attr_" + suffix
	trashTable := attributeTable + "_trash"
	t.Cleanup(func() {
		_, _ = db.Exec("DROP TABLE IF EXISTS `" + trashTable + "`")
		_, _ = db.Exec("DROP TABLE IF EXISTS `" + attributeTable + "`")
		_, _ = db.Exec("DROP TABLE IF EXISTS `" + entityTable + "_trash`")
		_, _ = db.Exec("DROP TABLE IF EXISTS `" + entityTable + "`")
	})

	// Build the pre-fix shape deliberately: both attribute tables use TEXT.
	legacyAttributeSQL := func(table string, trash bool) string {
		trashColumns := ""
		if trash {
			trashColumns = ", deleted_at datetime not null, deleted_by varchar(40) not null"
		}
		return "CREATE TABLE `" + table + "` (" +
			"id varchar(40) not null primary key," +
			"entity_id varchar(40) not null," +
			"attribute_key varchar(255) not null," +
			"attribute_value text not null," +
			"created_at datetime not null," +
			"updated_at datetime not null" + trashColumns +
			")"
	}
	for _, stmt := range []string{
		legacyAttributeSQL(attributeTable, false),
		legacyAttributeSQL(trashTable, true),
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("create legacy table: %v", err)
		}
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

	for _, table := range []string{attributeTable, trashTable} {
		var dataType string
		if err := db.QueryRow(
			"select data_type from information_schema.columns where table_schema = database() and table_name = ? and column_name = ?",
			table, COLUMN_ATTRIBUTE_VALUE,
		).Scan(&dataType); err != nil {
			t.Fatalf("inspect %s: %v", table, err)
		}
		if !strings.EqualFold(dataType, "longtext") {
			t.Fatalf("%s.%s type = %s, want longtext", table, COLUMN_ATTRIBUTE_VALUE, dataType)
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

	if err := store.MigrateDown(context.Background()); err != nil {
		t.Fatal(err)
	}
}
