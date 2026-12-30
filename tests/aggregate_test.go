package tests

import (
	"testing"

	"webtyp.com/postgres"
	"webtyp.com/storage"
)

func TestPostgresAggregateSelect(t *testing.T) {
	var adapter postgres.PostgresAdapter
	plan, err := adapter.Compile(storage.Query{
		Action:     storage.ActionReadAll,
		Table:      "reservation",
		Columns:    []string{"status"},
		Aggregates: []storage.Aggregate{storage.CountAll(), storage.Sum("price_snapshot")},
		Conditions: []storage.Condition{storage.Eq("tenant_id", "t1")},
		GroupBy:    []string{"status"},
	}, nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	want := `SELECT "status", COUNT(*), COALESCE(SUM("price_snapshot"), 0) FROM "reservation" WHERE "tenant_id" = $1 GROUP BY "status"`
	if plan.Query != want {
		t.Fatalf("SQL =\n  %s\nwant:\n  %s", plan.Query, want)
	}
}
