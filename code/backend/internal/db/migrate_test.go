package db

import (
	"context"
	"fmt"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestMigrateAppliesEachFileOnce(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	schema := fmt.Sprintf("mig_%d", time.Now().UnixNano())

	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil { //nolint:gosec // the name is generated in this test
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE") //nolint:gosec // the name is generated in this test
	})

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	files := fstest.MapFS{
		"20260101000001_a.up.sql":   {Data: []byte("CREATE TABLE a (id int)")},
		"20260101000001_a.down.sql": {Data: []byte("DROP TABLE a")},
		"20260101000002_b.up.sql":   {Data: []byte("CREATE TABLE b (id int);\nINSERT INTO b VALUES (1);")},
	}
	for i := 0; i < 2; i++ {
		if err := Migrate(ctx, pool, files); err != nil {
			t.Fatalf("run %d: %v", i+1, err)
		}
	}

	var versions, rows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&versions); err != nil {
		t.Fatal(err)
	}
	if versions != 2 {
		t.Errorf("schema_migrations has %d versions, want 2", versions)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM b`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 1 {
		t.Errorf("b has %d rows, want 1: a second run must not re-apply a file", rows)
	}
}
