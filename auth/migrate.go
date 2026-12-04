package auth

import (
	"context"
	"embed"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nayanjaiswal1/kit/db"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

var Migrations, _ = fs.Sub(migrationsFS, "migrations")

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	return db.Migrate(ctx, pool, db.MigrateConfig{FS: Migrations, Table: "kit_auth_migrations", LockID: 0x6b69_7461_7574_6800})
}
