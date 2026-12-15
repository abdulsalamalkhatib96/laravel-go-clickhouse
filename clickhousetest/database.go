// Package clickhousetest provisions isolated, disposable integration databases.
package clickhousetest

import (
	"context"
	ch "github.com/abdulsalamalkhatib96/laravel-go-clickhouse"
	"github.com/google/uuid"
	"strings"
	"testing"
	"time"
)

func Database(t testing.TB, p ch.Pool) *ch.Connection {
	t.Helper()
	open := func(p ch.Pool) *ch.Connection {
		m, e := ch.NewManager(ch.Config{"test": p})
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() {
			if e := m.Close(); e != nil {
				t.Error(e)
			}
		})
		c, e := m.Connection("test")
		if e != nil {
			t.Fatal(e)
		}
		return c
	}
	admin := open(p)
	name := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if e := admin.Exec(t.Context(), "CREATE DATABASE "+name); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if e := admin.Exec(ctx, "DROP DATABASE "+name+" SYNC"); e != nil {
			t.Error(e)
		}
	})
	p.Database = name
	return open(p)
}
