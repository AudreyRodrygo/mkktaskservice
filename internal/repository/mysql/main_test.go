//go:build integration

package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	tcmysql "github.com/testcontainers/testcontainers-go/modules/mysql"
)

var testDB *sql.DB

func TestMain(m *testing.M) {
	ctx := context.Background()

	// один контейнер на весь пакет — так тесты не ждут MySQL каждый раз
	container, err := tcmysql.Run(ctx, "mysql:8.0",
		tcmysql.WithDatabase("taskservice"),
		tcmysql.WithUsername("test"),
		tcmysql.WithPassword("test"),
	)
	if err != nil {
		log.Fatalf("mysql container: %v", err)
	}

	dsn, err := container.ConnectionString(ctx, "parseTime=true", "multiStatements=true")
	if err != nil {
		log.Fatalf("mysql dsn: %v", err)
	}

	testDB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("mysql open: %v", err)
	}
	testDB.SetConnMaxLifetime(time.Minute)

	if err := applyMigrations(testDB); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	code := m.Run()

	testDB.Close()
	if err := container.Terminate(ctx); err != nil {
		log.Printf("terminate: %v", err)
	}
	os.Exit(code)
}

// накатываем те же миграции, что и в проде
func applyMigrations(db *sql.DB) error {
	files, err := filepath.Glob("../../../migrations/*.up.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)

	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		if _, err := db.Exec(string(raw)); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
	}
	return nil
}

// чистая база перед каждым тестом
func cleanup(t *testing.T) {
	t.Helper()
	tables := []string{"task_comments", "task_history", "tasks", "team_members", "teams", "users"}

	if _, err := testDB.Exec("SET FOREIGN_KEY_CHECKS = 0"); err != nil {
		t.Fatal(err)
	}
	for _, table := range tables {
		if _, err := testDB.Exec("TRUNCATE TABLE " + table); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := testDB.Exec("SET FOREIGN_KEY_CHECKS = 1"); err != nil {
		t.Fatal(err)
	}
}

func mustExec(t *testing.T, query string, args ...any) int64 {
	t.Helper()
	res, err := testDB.Exec(query, args...)
	if err != nil {
		t.Fatalf("exec %s: %v", strings.Fields(query)[0], err)
	}
	id, _ := res.LastInsertId()
	return id
}
