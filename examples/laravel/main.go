package main

import (
	"context"
	"fmt"
	ch "github.com/abdulsalamalkhatib96/laravel-go-clickhouse"
	analytics "github.com/abdulsalamalkhatib96/laravel-go-clickhouse/laravel"
	"github.com/abdulsalamalkhatib96/laravel-go-clickhouse/schema"
	"go.laravel.com"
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
	pkg := analytics.Package{Manager: m, Commands: true, Migrations: &schema.Runner{Connection: c, Database: p.Database, Plan: []schema.Migration{{Version: 1, SQL: "CREATE TABLE example_events (id UUID) ENGINE=MergeTree ORDER BY id"}}}}
	app, e := laravel.New(laravel.Options{Packages: []laravel.Package{pkg}})
	if e != nil {
		return e
	}
	defer app.Close()
	return app.Run(context.Background())
}
func main() {
	if run() != nil {
		fmt.Fprintln(os.Stderr, "Analytics command failed")
		os.Exit(1)
	}
}
