package clickhouse

import (
	"context"
	"errors"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"slices"
)

func (c *Connection) Ping(ctx context.Context) error {
	x, end, e := c.start(ctx, "ping")
	if e != nil {
		return e
	}
	e = c.db.Ping(x)
	end(e, 0)
	return e
}

// All errors after dispatch are conservatively treated as potentially partial writes.
func outcome(e error) error {
	if e == nil {
		return nil
	}
	return errors.Join(ErrOutcomeUnknown, e)
}
func (c *Connection) Exec(ctx context.Context, q string, args ...any) error {
	x, end, e := c.start(ctx, "exec")
	if e != nil {
		return e
	}
	e = outcome(c.db.Exec(x, q, args...))
	end(e, 0)
	return e
}

type Rows interface {
	Next() bool
	Scan(...any) error
	Columns() []string
	Err() error
	Close() error
}
type rows struct {
	driver.Rows
	end     finish
	closed  bool
	scanErr error
	err     error
}

// Preserve the first scan failure for diagnostics. A scan error is returned
// directly to the caller and does not change the driver's Close contract.
func (r *rows) Scan(dest ...any) error {
	err := r.Rows.Scan(dest...)
	if err != nil && r.scanErr == nil {
		r.scanErr = err
	}
	return err
}

func (r *rows) Close() error {
	if !r.closed {
		r.closed = true
		r.err = r.Rows.Close()
		r.end(errors.Join(r.scanErr, r.Err(), r.err), 0)
	}
	return r.err
}
func (c *Connection) Query(ctx context.Context, q string, args ...any) (Rows, error) {
	x, end, e := c.start(ctx, "query")
	if e != nil {
		return nil, e
	}
	r, e := c.db.Query(x, q, args...)
	if e != nil {
		end(e, 0)
		return nil, e
	}
	return &rows{Rows: r, end: end}, nil
}

var ErrColumns = errors.New("unexpected result columns")

// Collect owns r. Aliases must match in order. The caller controls scan types.
func Collect[T any](r Rows, columns []string, scan func(Rows) (T, error)) (out []T, err error) {
	defer func() {
		err = errors.Join(err, r.Close())
		if err != nil {
			out = nil
		}
	}()
	if !slices.Equal(r.Columns(), columns) {
		return nil, ErrColumns
	}
	for r.Next() {
		v, e := scan(r)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, r.Err()
}
