package auth

import (
	"context"
	"testing"

	"github.com/nayanjaiswal1/kit/db/dbtest"
)

func TestMigrateCreatesSessionTablesAndIsRerunnable(t *testing.T) {
	pool := dbtest.New(t, nil)
	dbtest.Exec(t, pool, `CREATE TABLE users (id UUID PRIMARY KEY DEFAULT gen_random_uuid())`)
	for range 2 {
		if err := Migrate(context.Background(), pool); err != nil {
			t.Fatal(err)
		}
	}
	dbtest.Exec(t, pool, `INSERT INTO users DEFAULT VALUES`)
	dbtest.Exec(t, pool, `INSERT INTO refresh_tokens (user_id, token_hash, family_id, expires_at)
		SELECT id, 'h', gen_random_uuid(), now() FROM users`)
	dbtest.Exec(t, pool, `INSERT INTO oauth_exchanges (token_hash, user_id, nonce_hash, expires_at)
		SELECT 'h', id, 'n', now() FROM users`)
}
