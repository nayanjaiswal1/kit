package db

import (
	"reflect"
	"testing"
)

func TestDivergedMigrations(t *testing.T) {
	known := []string{"001_baseline.sql", "002_leetcode_and_platform_upgrades.sql"}
	cases := []struct {
		name    string
		applied []string
		want    []string
	}{
		{"fresh database", nil, nil},
		{"matching chain", []string{"001_baseline.sql", "002_leetcode_and_platform_upgrades.sql"}, nil},
		{"pre-baseline chain", []string{"001_baseline.sql", "002_backfill_roadmap_ids.sql", "006_cancel_platform_recipes_sync.sql"}, []string{"002_backfill_roadmap_ids.sql"}},
		{"newer release (rollback)", []string{"001_baseline.sql", "003_future.sql"}, nil},
	}
	for _, c := range cases {
		if got := Diverged(c.applied, known); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
