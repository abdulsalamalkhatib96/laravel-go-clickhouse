//go:build integration

package clickhouse_test

import (
	"context"
	"crypto/x509"
	"errors"
	ch "github.com/abdulsalamalkhatib96/laravel-go-clickhouse"
	"github.com/abdulsalamalkhatib96/laravel-go-clickhouse/clickhousetest"
	"github.com/abdulsalamalkhatib96/laravel-go-clickhouse/examples/analytics"
	"github.com/abdulsalamalkhatib96/laravel-go-clickhouse/examples/outbox"
	"github.com/abdulsalamalkhatib96/laravel-go-clickhouse/schema"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"testing"
	"time"
)

func must(t testing.TB, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func pool(t testing.TB) ch.Pool { p, e := ch.FromEnv(); must(t, e); p.Compression = "lz4"; return p }
func TestTransport(t *testing.T) {
	ctx := t.Context()
	p := pool(t)
	bad := p
	bad.Username = "missing_" + uuid.NewString()
	web, e := ch.ParseURL(os.Getenv("CLICKHOUSE_HTTP_URL"), "http")
	must(t, e)
	target, e := url.Parse("http://" + web.Address)
	must(t, e)
	// A passwordless test server cannot authenticate client certificates.
	token := uuid.NewString()
	forward := httputil.NewSingleHostReverseProxy(target)
	proxy := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if web.Password == "" {
			if r.Header.Get("X-ClickHouse-Key") != token {
				w.WriteHeader(403)
				return
			}
			r.Header.Del("X-ClickHouse-Key")
		}
		forward.ServeHTTP(w, r)
	}))
	defer proxy.Close()
	tls, e := ch.ParseURL(proxy.URL+"/"+web.Database, "http")
	must(t, e)
	tls.Username = web.Username
	tls.Password = web.Password
	if tls.Password == "" {
		tls.Password = token
	}
	untrusted := tls
	tls.Roots = x509.NewCertPool()
	tls.Roots.AddCert(proxy.Certificate())
	m, e := ch.NewManager(ch.Config{"good": p, "bad": bad, "http": web, "trusted": tls, "untrusted": untrusted})
	must(t, e)
	defer m.Close()
	for _, name := range []string{"bad", "untrusted", "good", "http", "trusted"} {
		c, e := m.Connection(name)
		must(t, e)
		e = c.Ping(ctx)
		if name == "bad" || name == "untrusted" {
			if e == nil {
				t.Fatalf("%s accepted", name)
			}
			continue
		}
		must(t, e)
		r, e := c.Query(ctx, "SELECT 1 AS n")
		must(t, e)
		if !r.Next() {
			t.Fatal(r.Err())
		}
		must(t, r.Close())
	}
	c, _ := m.Connection("good")
	timeout, cancel := context.WithTimeout(ctx, 30*time.Millisecond)
	defer cancel()
	r, e := c.Query(timeout, "SELECT sleep(1)")
	if e == nil {
		for r.Next() {
		}
		e = errors.Join(r.Err(), r.Close())
	}
	if e == nil {
		t.Fatal("timeout ignored")
	}
	must(t, m.Close())
	if !errors.Is(c.Ping(ctx), ch.ErrClosed) {
		t.Fatal("still open")
	}
}
func TestRoundTrip(t *testing.T) {
	c := clickhousetest.Database(t, pool(t))
	ctx := t.Context()
	run := schema.Runner{Connection: c, Database: c.Database(), Plan: []schema.Migration{{Version: 1, SQL: analytics.Create}}}
	must(t, run.Apply(ctx))
	must(t, run.Apply(ctx))
	run.Plan[0].SQL += " "
	if _, e := run.Status(ctx); !errors.Is(e, schema.ErrDrift) {
		t.Fatal(e)
	}
	now := time.Date(2026, 12, 15, 12, 15, 0, 123000000, time.UTC)
	event := analytics.Event{ID: uuid.New(), Game: 9, Amount: "99999999999999.999999", Currency: "AED", Occurred: now.Add(-48 * time.Hour), Ingested: now}
	lost := errors.New("ack failed")
	e := outbox.Deliver(ctx, c, []analytics.Event{event}, func(context.Context, []uuid.UUID) error { return lost })
	if !errors.Is(e, lost) || !errors.Is(e, ch.ErrOutcomeUnknown) {
		t.Fatal(e)
	}
	r, e := c.Query(ctx, "SELECT event_id,amount,occurred_at,[toUInt64(7)],CAST(NULL AS Nullable(String)) FROM wager_events")
	must(t, e)
	defer r.Close()
	var id uuid.UUID
	var d decimal.Decimal
	var stamp time.Time
	var a []uint64
	var nullable *string
	if !r.Next() {
		t.Fatal(r.Err())
	}
	must(t, r.Scan(&id, &d, &stamp, &a, &nullable))
	if id != event.ID || d.String() != event.Amount || !stamp.Equal(event.Occurred) || len(a) != 1 || a[0] != 7 || nullable != nil {
		t.Fatal("type mismatch")
	}
	must(t, r.Close())
	b, e := c.Batch(ctx, "INSERT INTO wager_events")
	must(t, e)
	must(t, b.Abort())
	if !errors.Is(b.Send(), ch.ErrBatchDone) {
		t.Fatal("reused")
	}
	b, e = c.Batch(ctx, "INSERT INTO wager_events")
	must(t, e)
	if b.Append("bad") == nil || !errors.Is(b.Send(), ch.ErrBatchDone) {
		t.Fatal("invalid append")
	}
	must(t, analytics.Insert(ctx, c, []analytics.Event{event}))
	for _, q := range []string{analytics.Hourly, analytics.Rankings} {
		args := []any{event.Occurred.Truncate(time.Hour), now}
		if q == analytics.Rankings {
			args = append(args, "AED")
		}
		rows, e := c.Query(ctx, q, args...)
		must(t, e)
		if !rows.Next() {
			t.Fatal(rows.Err())
		}
		must(t, rows.Close())
	}
	r, e = c.Query(ctx, "SELECT count(), uniqExact(event_id) FROM wager_events")
	must(t, e)
	defer r.Close()
	var count, distinct uint64
	if !r.Next() {
		t.Fatal(r.Err())
	}
	must(t, r.Scan(&count, &distinct))
	if count != 2 || distinct != 1 {
		t.Fatal(count, distinct)
	}
}
func TestUncertainDDL(t *testing.T) {
	c := clickhousetest.Database(t, pool(t))
	r := schema.Runner{Connection: c, Database: c.Database(), Plan: []schema.Migration{{Version: 1, SQL: "CREATE TABLE broken ("}}}
	if e := r.Apply(t.Context()); e == nil {
		t.Fatal("invalid DDL succeeded")
	}
	if e := r.Apply(t.Context()); !errors.Is(e, schema.ErrBlocked) {
		t.Fatal(e)
	}
}

func BenchmarkIngest(b *testing.B) {
	c := clickhousetest.Database(b, pool(b))
	must(b, c.Exec(b.Context(), analytics.Create))
	now := time.Now().UTC().Truncate(time.Millisecond)
	events := make([]analytics.Event, 5000)
	for i := range events {
		events[i] = analytics.Event{ID: uuid.New(), Game: uint64(i % 100), Currency: "AED", Amount: "1234.567890", Occurred: now, Ingested: now}
	}
	b.ReportAllocs()
	for b.Loop() {
		must(b, analytics.Insert(b.Context(), c, events))
	}
	b.ReportMetric(float64(5000*b.N)/b.Elapsed().Seconds(), "rows/s")
}

func TestStatementLimitsAtServer(t *testing.T) {
	p := pool(t)
	p.Limits = ch.Limits{ReadRows: 5000, Seconds: 20}
	c := clickhousetest.Database(t, p)
	for _, tc := range []struct {
		limits        ch.Limits
		rows, seconds uint64
	}{
		{ch.Limits{ReadRows: 50000, Seconds: 10}, 5000, 10},
		{ch.Limits{ReadRows: 2500, Seconds: 40}, 2500, 20},
		{ch.Limits{}, 5000, 20},
	} {
		ctx := ch.WithOptions(t.Context(), ch.Options{Limits: tc.limits})
		r, e := c.Query(ctx, "SELECT toUInt64(getSetting('max_rows_to_read')),toUInt64(getSetting('max_execution_time'))")
		must(t, e)
		defer r.Close()
		if !r.Next() {
			t.Fatal("missing settings", r.Err())
		}
		var rows, seconds uint64
		must(t, r.Scan(&rows, &seconds))
		must(t, r.Close())
		if rows != tc.rows || seconds != tc.seconds {
			t.Fatal("unexpected limits", rows, seconds)
		}
	}
}
