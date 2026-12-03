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

// Migrations holds the refresh_tokens and oauth_exchanges tables. Use them with
// Config.RefreshTable "refresh_tokens" and oauth.Config.ExchangeTable
// "oauth_exchanges".
var Migrations, _ = fs.Sub(migrationsFS, "migrations")

// Migrate creates kit's auth tables, tracked in kit_auth_migrations so kit's
// versions never collide with the app's. Run it after the app's own
// migrations: the tables reference users(id UUID).
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	return db.Migrate(ctx, pool, db.MigrateConfig{FS: Migrations, Table: "kit_auth_migrations", LockID: 0x6b69_7461_7574_6800})
}
