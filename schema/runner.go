// Package schema runs trusted single-statement DDL under an external deployment lock.
package schema

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	ch "github.com/abdulsalamalkhatib96/laravel-go-clickhouse"
	"strings"
)

var (
	ErrDrift   = errors.New("migration history differs from plan")
	ErrBlocked = errors.New("incomplete migration: reconcile before replay")
)

type Migration struct {
	Version uint64
	SQL     string
}
type Runner struct {
	Connection *ch.Connection
	Database   string
	Plan       []Migration
}
type Entry struct {
	Version         uint64
	Checksum, State string
}

func (m Migration) sum() string { return fmt.Sprintf("%x", sha256.Sum256([]byte(m.SQL))) }
func (r Runner) validate() error {
	if r.Connection == nil || r.Database != r.Connection.Database() {
		return ch.ErrConfig
	}
	var last uint64
	for _, m := range r.Plan {
		fields := strings.Fields(m.SQL)
		if m.Version <= last || len(fields) == 0 {
			return ErrDrift
		}
		switch strings.ToUpper(fields[0]) {
		case "CREATE", "ALTER", "RENAME", "DROP", "TRUNCATE":
		default:
			return ErrDrift
		}
		last = m.Version
	}
	return nil
}

const journal = "laravel_ch_migrations"

func check(plan []Migration, h []Entry) (int, error) {
	for i, v := range h {
		j := i / 2
		if j >= len(plan) || v.Version != plan[j].Version || v.Checksum != plan[j].sum() {
			return j, ErrDrift
		}
		if (i%2 == 0 && v.State != "applying") || (i%2 == 1 && v.State != "applied") {
			return j, ErrBlocked
		}
	}
	if len(h)%2 != 0 {
		return len(h) / 2, ErrBlocked
	}
	return len(h) / 2, nil
}

// Status returns the confirmed prefix. It never creates a journal.
func (r Runner) Status(ctx context.Context) (int, error) {
	if e := r.validate(); e != nil {
		return 0, e
	}
	rows, e := r.Connection.Query(ctx, "EXISTS TABLE "+journal)
	if e != nil {
		return 0, e
	}
	var exists uint8
	if !rows.Next() {
		return 0, errors.Join(ErrBlocked, rows.Err(), rows.Close())
	}
	e = rows.Scan(&exists)
	if e = errors.Join(e, rows.Close()); e != nil || exists == 0 {
		return 0, e
	}
	rows, e = r.Connection.Query(ctx, "SELECT version, checksum, state FROM "+journal+" ORDER BY version, phase")
	if e != nil {
		return 0, e
	}
	h, e := ch.Collect(rows, []string{"version", "checksum", "state"}, func(row ch.Rows) (Entry, error) {
		var v Entry
		e := row.Scan(&v.Version, &v.Checksum, &v.State)
		return v, e
	})
	if e != nil {
		return 0, e
	}
	return check(r.Plan, h)
}
func (r Runner) mark(ctx context.Context, m Migration, state string, phase uint8) error {
	b, e := r.Connection.Batch(ctx, "INSERT INTO "+journal+" (version, checksum, state, phase)")
	if e != nil {
		return e
	}
	defer b.Close()
	if e = b.Append(m.Version, m.sum(), state, phase); e != nil {
		return e
	}
	return b.Send()
}
func (r Runner) Apply(ctx context.Context) error {
	if e := r.validate(); e != nil {
		return e
	}
	if e := r.Connection.Exec(ctx, "CREATE TABLE IF NOT EXISTS "+journal+" (version UInt64, checksum String, state String, phase UInt8, logged_at DateTime64(3,'UTC') DEFAULT now64(3)) ENGINE=MergeTree ORDER BY (version, phase)"); e != nil {
		return e
	}
	n, e := r.Status(ctx)
	if e != nil {
		return e
	}
	for _, m := range r.Plan[n:] {
		if e = r.mark(ctx, m, "applying", 1); e != nil {
			return e
		}
		if e = r.Connection.Exec(ctx, m.SQL); e != nil {
			return errors.Join(e, r.mark(ctx, m, "uncertain", 2))
		}
		if e = r.mark(ctx, m, "applied", 2); e != nil {
			return errors.Join(ErrBlocked, e)
		}
	}
	return nil
}
