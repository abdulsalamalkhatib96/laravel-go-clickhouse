package clickhouse

import (
	"context"
	ch "github.com/ClickHouse/clickhouse-go/v2"
	"github.com/google/uuid"
	"sync/atomic"
	"time"
)

type Limits struct{ Memory, ReadRows, ReadBytes, ResultRows, ResultBytes, Seconds uint64 }

func (l Limits) defaults(d Limits) Limits {
	fill := func(a, b uint64) uint64 {
		if a == 0 {
			return b
		}
		return min(a, b)
	}
	return Limits{fill(l.Memory, d.Memory), fill(l.ReadRows, d.ReadRows), fill(l.ReadBytes, d.ReadBytes), fill(l.ResultRows, d.ResultRows), fill(l.ResultBytes, d.ResultBytes), fill(l.Seconds, d.Seconds)}
}
func (l Limits) settings() ch.Settings {
	return ch.Settings{"max_memory_usage": l.Memory, "max_rows_to_read": l.ReadRows, "max_bytes_to_read": l.ReadBytes, "max_result_rows": l.ResultRows, "max_result_bytes": l.ResultBytes, "max_execution_time": l.Seconds}
}

type Event struct {
	Pool, Operation, ID    string
	Duration               time.Duration
	Rows, Bytes, BatchSize uint64
	Failed                 bool
}
type Options struct {
	ID      uuid.UUID
	Limits  Limits
	Observe func(Event)
}
type key struct{}

func WithOptions(ctx context.Context, o Options) context.Context {
	return context.WithValue(ctx, key{}, o)
}

type finish func(error, uint64)

func (c *Connection) start(ctx context.Context, op string) (context.Context, finish, error) {
	if c.owner.closed.Load() {
		return nil, nil, ErrClosed
	}
	if e := ctx.Err(); e != nil {
		return nil, nil, e
	}
	opts, _ := ctx.Value(key{}).(Options)
	if opts.ID == uuid.Nil {
		var e error
		opts.ID, e = uuid.NewRandom()
		if e != nil {
			return nil, nil, e
		}
	}
	id := opts.ID.String()
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	var rows, bytes atomic.Uint64
	ctx = ch.Context(ctx, ch.WithQueryID(id), ch.WithSettings(opts.Limits.defaults(c.limits).settings()), ch.WithProgress(func(p *ch.Progress) { rows.Add(p.Rows); bytes.Add(p.Bytes) }))
	return ctx, func(e error, n uint64) {
		cancel()
		if opts.Observe != nil {
			opts.Observe(Event{c.name, op, id, time.Since(start), rows.Load(), bytes.Load(), n, e != nil})
		}
	}, nil
}
