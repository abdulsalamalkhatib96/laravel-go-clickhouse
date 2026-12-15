//go:build integration

package clickhouse_test

import (
	"errors"
	"os"
	"testing"
	"time"

	ch "github.com/abdulsalamalkhatib96/laravel-go-clickhouse"
	"github.com/abdulsalamalkhatib96/laravel-go-clickhouse/examples/analytics"
	"github.com/abdulsalamalkhatib96/laravel-go-clickhouse/schema"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// TestCrashRecovery runs across two test processes on the same disposable
// database. Only the workflow owns and restarts the service container.
func TestCrashRecovery(t *testing.T) {
	phase := os.Getenv("CLICKHOUSE_RECOVERY_PHASE")
	if phase == "" {
		t.Skip("requires the dedicated CI recovery database")
	}
	if (phase != "write" && phase != "verify") || os.Getenv("CLICKHOUSE_URL") != "clickhouse://127.0.0.1:19000/lg_ci_recovery" {
		t.Fatal("invalid recovery fixture")
	}
	ctx := t.Context()
	m, err := ch.NewManager(ch.Config{"recovery": pool(t)})
	must(t, err)
	defer func() { must(t, m.Close()) }()
	c, err := m.Connection("recovery")
	must(t, err)
	r := schema.Runner{Connection: c, Database: c.Database(), Plan: []schema.Migration{{Version: 1, SQL: analytics.Create}}}
	if phase == "write" {
		must(t, r.Apply(ctx))
		stamp := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
		events := make([]analytics.Event, 5000)
		for batch := 0; batch < 10; batch++ {
			for i := range events {
				events[i] = analytics.Event{ID: uuid.New(), Game: uint64(i % 100), Amount: "1.234567", Currency: "AED", Occurred: stamp, Ingested: stamp}
			}
			must(t, analytics.Insert(ctx, c, events))
		}
	}
	// A failed DDL must keep its uncertain state after a server crash.
	r.Plan = append(r.Plan, schema.Migration{Version: 2, SQL: "CREATE TABLE incomplete ("})
	if phase == "write" && r.Apply(ctx) == nil {
		t.Fatal("unexpected DDL success")
	}
	n, err := r.Status(ctx)
	if n != 1 || !errors.Is(err, schema.ErrBlocked) {
		t.Fatalf("migration prefix %d, error %v", n, err)
	}
	if err = r.Apply(ctx); !errors.Is(err, schema.ErrBlocked) {
		t.Fatalf("uncertain migration was not blocked: %v", err)
	}
	rows, err := c.Query(ctx, "SELECT count(), uniqExact(event_id), sum(amount) FROM wager_events")
	must(t, err)
	defer rows.Close()
	if !rows.Next() {
		t.Fatal("missing aggregate", rows.Err())
	}
	var count, distinct uint64
	var total decimal.Decimal
	must(t, rows.Scan(&count, &distinct, &total))
	if count != 50000 || distinct != count || !total.Equal(decimal.RequireFromString("61728.350000")) {
		t.Fatal("inconsistent events", count, distinct, total)
	}
	if rows.Next() {
		t.Fatal("unexpected extra result")
	}
	must(t, rows.Err())
}
