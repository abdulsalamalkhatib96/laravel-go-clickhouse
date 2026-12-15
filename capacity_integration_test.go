//go:build integration

package clickhouse_test

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	ch "github.com/abdulsalamalkhatib96/laravel-go-clickhouse"
	"github.com/abdulsalamalkhatib96/laravel-go-clickhouse/examples/analytics"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

const capacityRows = 1_000_000

var currencies = []string{"AED", "TRY", "USD"}
var cutoff = time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)

type summaryKey struct {
	game     uint64
	currency string
}
type expectedSummary struct {
	counts map[string]uint64
	totals map[string]int64
	week   map[summaryKey]int64
	day    map[summaryKey]int64
}

func makeSummary() expectedSummary {
	return expectedSummary{map[string]uint64{}, map[string]int64{}, map[summaryKey]int64{}, map[summaryKey]int64{}}
}

// Derive immutable inputs and a separate integer-micro-unit reference result.
// Include late arrivals, signed corrections, skew and both window boundaries.
func (s expectedSummary) event(i int) analytics.Event {
	n := uint64(i + 1)
	var id uuid.UUID
	binary.BigEndian.PutUint64(id[8:], n)
	id[6], id[8] = 0x40, 0x80
	game := n%100 + 1
	if n%4 == 0 {
		game = 1
	}
	cur := currencies[(n/7)%3]
	stamp := cutoff.Add(time.Duration((n*7919)%(14*86400))*time.Second - 13*24*time.Hour)
	if i < 4 {
		stamp = cutoff.Add([]time.Duration{-7 * 24 * time.Hour, -24 * time.Hour, -time.Millisecond, 0}[i])
	}
	micro := int64(n*17713%1_000_000_000 + 1)
	if n%31 == 0 {
		micro = -micro
	}
	key := summaryKey{game, cur}
	s.counts[cur]++
	s.totals[cur] += micro
	if stamp.Before(cutoff) {
		if !stamp.Before(cutoff.Add(-7 * 24 * time.Hour)) {
			s.week[key] += micro
		}
		if !stamp.Before(cutoff.Add(-24 * time.Hour)) {
			s.day[key] += micro
		}
	}
	return analytics.Event{ID: id, Game: game, Currency: cur, Amount: decimal.New(micro, -6).StringFixed(6), Occurred: stamp, Ingested: stamp.Add(time.Duration(n%180) * time.Minute)}
}

func checkRank(ctx context.Context, c *ch.Connection, currency string, days int, want map[summaryKey]int64) error {
	rows, e := c.Query(ctx, analytics.Rankings, cutoff.AddDate(0, 0, -days), cutoff, currency)
	if e != nil {
		return e
	}
	defer rows.Close()
	seen := map[uint64]bool{}
	var last decimal.Decimal
	var prev uint64
	for rows.Next() {
		var id uint64
		var total decimal.Decimal
		if e = rows.Scan(&id, &total); e != nil {
			return e
		}
		if seen[id] || len(seen) > 0 && (last.LessThan(total) || last.Equal(total) && prev >= id) {
			return fmt.Errorf("invalid rank order")
		}
		if want != nil {
			micro, ok := want[summaryKey{id, currency}]
			if !ok || !decimal.New(micro, -6).Equal(total) {
				return fmt.Errorf("incorrect %s total for game %d", currency, id)
			}
		}
		seen[id] = true
		last, prev = total, id
	}
	if e = rows.Err(); e != nil {
		return e
	}
	if want != nil {
		for k := range want {
			if k.currency == currency && !seen[k.game] {
				return fmt.Errorf("missing game %d", k.game)
			}
		}
	}
	return rows.Close()
}
func p95(d []time.Duration) time.Duration { slices.Sort(d); return d[(len(d)*95+99)/100-1] }

// TestAnalyticsCapacity has two phases separated by a real container restart.
// The workflow creates the database. Neither phase accepts an external DSN.
func TestAnalyticsCapacity(t *testing.T) {
	phase := os.Getenv("CLICKHOUSE_CAPACITY_PHASE")
	if phase == "" {
		t.Skip("requires dedicated disposable CI instance")
	}
	if (phase != "ingest" && phase != "report") || os.Getenv("CLICKHOUSE_URL") != "clickhouse://127.0.0.1:19000/lg_ci_capacity" {
		t.Fatal("invalid capacity fixture")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	m, e := ch.NewManager(ch.Config{"bench": pool(t)})
	must(t, e)
	defer func() { must(t, m.Close()) }()
	c, e := m.Connection("bench")
	must(t, e)
	s := makeSummary()
	if phase == "ingest" {
		must(t, c.Exec(ctx, analytics.Create))
		offset := 0
		for _, size := range []int{5000, 20000} {
			var times []time.Duration
			var readTimes []time.Duration
			start := time.Now()
			for batch := 0; batch < 40; batch++ {
				events := make([]analytics.Event, size)
				for i := range events {
					events[i] = s.event(offset + i)
				}
				offset += size
				read := make(chan error, 1)
				rstart := time.Now()
				go func() {
					err := checkRank(ctx, c, currencies[batch%3], 7, nil)
					readTimes = append(readTimes, time.Since(rstart))
					read <- err
				}()
				before := time.Now()
				err := analytics.Insert(ctx, c, events)
				times = append(times, time.Since(before))
				must(t, <-read)
				must(t, err)
			}
			t.Logf("capacity batch=%d rows=%d rate=%.0f rows/s insert_p95=%s concurrent_rank_p95=%s", size, 40*size, float64(40*size)/time.Since(start).Seconds(), p95(times), p95(readTimes))
		}
		if offset != capacityRows {
			t.Fatal("invalid row count")
		}
		return
	}
	for i := 0; i < capacityRows; i++ {
		s.event(i)
	}
	start := time.Now()
	must(t, checkRank(ctx, c, "AED", 7, s.week))
	t.Logf("capacity first_week_after_restart=%s", time.Since(start))
	for _, d := range []int{1, 7} {
		want := s.day
		if d == 7 {
			want = s.week
		}
		var samples []time.Duration
		for i := 0; i < 60; i++ {
			start = time.Now()
			must(t, checkRank(ctx, c, currencies[i%3], d, want))
			samples = append(samples, time.Since(start))
		}
		t.Logf("capacity days=%d warm_p95=%s", d, p95(samples))
	}
	r, e := c.Query(ctx, "SELECT currency,count(),uniqExact(event_id),sum(amount) FROM wager_events GROUP BY currency")
	must(t, e)
	defer r.Close()
	for r.Next() {
		var currency string
		var count, unique uint64
		var amount decimal.Decimal
		must(t, r.Scan(&currency, &count, &unique, &amount))
		if count == 0 || count != unique || s.counts[currency] != count || !amount.Equal(decimal.New(s.totals[currency], -6)) {
			t.Fatal("failed currency reconciliation", currency)
		}
		delete(s.counts, currency)
	}
	must(t, r.Err())
	must(t, r.Close())
	if len(s.counts) != 0 {
		t.Fatal("missing currency totals")
	}
	t.Logf("capacity reconciled=%d currencies=%d", capacityRows, len(currencies))
}
