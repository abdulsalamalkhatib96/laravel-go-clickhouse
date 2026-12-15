package main

import (
	"context"
	"fmt"
	ch "github.com/abdulsalamalkhatib96/laravel-go-clickhouse"
	"os"
)

func run() error {
	p, e := ch.FromEnv()
	if e != nil {
		return e
	}
	m, e := ch.NewManager(ch.Config{"reports": p})
	if e != nil {
		return e
	}
	defer m.Close()
	c, e := m.Connection("reports")
	if e != nil {
		return e
	}
	r, e := c.Query(context.Background(), "SELECT toUInt64(?) AS value", 42)
	if e != nil {
		return e
	}
	values, e := ch.Collect(r, []string{"value"}, func(r ch.Rows) (uint64, error) { var n uint64; e := r.Scan(&n); return n, e })
	if e == nil {
		fmt.Println(values)
	}
	return e
}
func main() {
	if run() != nil {
		fmt.Fprintln(os.Stderr, "Check analytics configuration and access")
		os.Exit(1)
	}
}
