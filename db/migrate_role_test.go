package db_test

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nayanjaiswal1/kit/db"
	"github.com/nayanjaiswal1/kit/db/dbtest"
)

func TestMigrateRunsForARoleThatCannotCreateTables(t *testing.T) {
	ctx := context.Background()
	mc := db.MigrateConfig{Table: "role_migrations", LockID: 7301, FS: fstest.MapFS{"001_things.sql": {Data: []byte("CREATE TABLE things (id INT)")}}}
	pool := dbtest.New(t, nil)
	if err := db.Migrate(ctx, pool, mc); err != nil {
		t.Fatalf("as the owner: %v", err)
	}
	role := pgx.Identifier{pool.Config().ConnConfig.RuntimeParams["search_path"][:20]}.Sanitize()
	var schema string
	if err := pool.QueryRow(ctx, "SELECT current_schema()").Scan(&schema); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "CREATE ROLE "+role+"; GRANT USAGE ON SCHEMA "+schema+" TO "+role+"; GRANT SELECT ON role_migrations TO "+role); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, "DROP OWNED BY "+role+"; DROP ROLE "+role) })

	cfg := pool.Config().Copy()
	cfg.ConnConfig.RuntimeParams["role"] = role[1 : len(role)-1]
	restricted, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer restricted.Close()
	if err := db.Migrate(ctx, restricted, mc); err != nil {
		t.Fatalf("nothing is pending, so the restricted role must pass: %v", err)
	}
	mc.FS = fstest.MapFS{"001_things.sql": {Data: []byte("SELECT 1")}, "002_more.sql": {Data: []byte("CREATE TABLE more (id INT)")}}
	if err := db.Migrate(ctx, restricted, mc); err == nil {
		t.Fatal("a pending schema change must fail for the restricted role")
	}
}
