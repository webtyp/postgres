package postgres

import (
	"database/sql"
	"testing"
)

func TestLimitPool_TwiceTheRequests(t *testing.T) {
	raw, err := sql.Open("postgres", "postgres://x@127.0.0.1:1/x")
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	limitPool(raw, 8)
	if got := raw.Stats().MaxOpenConnections; got != 16 {
		t.Fatalf("MaxOpenConnections = %d, want 16", got)
	}
}
