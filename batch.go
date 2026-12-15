package clickhouse

import (
	"context"
	"errors"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

var ErrBatchDone = errors.New("batch already finished")

// Batch has a single owner. Always defer Close, which aborts unfinished batches.
type Batch struct {
	raw  driver.Batch
	ctx  context.Context
	end  finish
	done bool
	n    uint64
}

func (c *Connection) Batch(ctx context.Context, sql string) (*Batch, error) {
	x, end, e := c.start(ctx, "batch")
	if e != nil {
		return nil, e
	}
	b, e := c.db.PrepareBatch(x, sql)
	if e != nil {
		end(e, 0)
		return nil, e
	}
	return &Batch{raw: b, ctx: x, end: end}, nil
}
func (b *Batch) Append(values ...any) error {
	if b.done {
		return ErrBatchDone
	}
	if e := b.ctx.Err(); e != nil {
		return b.abort(e)
	}
	if e := b.raw.Append(values...); e != nil {
		return b.abort(e)
	}
	b.n++
	return nil
}
func (b *Batch) Send() error {
	if b.done {
		return ErrBatchDone
	}
	if e := b.ctx.Err(); e != nil {
		return b.abort(e)
	}
	b.done = true
	e := outcome(b.raw.Send())
	b.end(e, b.n)
	return e
}
func (b *Batch) abort(reason error) error {
	b.done = true
	e := errors.Join(reason, b.raw.Abort())
	b.end(e, b.n)
	return e
}
func (b *Batch) Abort() error {
	if b.done {
		return ErrBatchDone
	}
	return b.abort(nil)
}
func (b *Batch) Close() error {
	if b.done {
		return nil
	}
	return b.Abort()
}
