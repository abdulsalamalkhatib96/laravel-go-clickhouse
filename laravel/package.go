// Package laravel experimentally integrates named analytics pools with Laravel Go.
package laravel

import (
	"context"
	"errors"
	ch "github.com/abdulsalamalkhatib96/laravel-go-clickhouse"
	"github.com/abdulsalamalkhatib96/laravel-go-clickhouse/schema"
	"go.laravel.com"
	"go.laravel.com/console"
)

type Package struct {
	Manager    *ch.Manager
	Commands   bool
	Migrations *schema.Runner
}

func (p Package) Register(r *laravel.Registrar) error {
	if p.Manager == nil {
		return ch.ErrConfig
	}
	r.Services(p.Manager)
	if p.Commands {
		r.Commands(command{"clickhouse:ping", "Ping configured analytics pools", p})
		if p.Migrations != nil {
			r.Commands(command{"clickhouse:migrate", "Apply analytics migrations", p}, command{"clickhouse:migrate:status", "Check analytics migration history", p})
		}
	}
	return nil
}
func From(ctx context.Context) *ch.Manager { return laravel.ServicesOf[*ch.Manager](ctx) }

type command struct {
	name, description string
	p                 Package
}

func (c command) Name() string        { return c.name }
func (c command) Description() string { return c.description }
func (c command) Run(ctx context.Context, out *console.Console) error {
	var e error
	switch c.name {
	case "clickhouse:ping":
		e = From(ctx).Ping(ctx)
	case "clickhouse:migrate":
		e = c.p.Migrations.Apply(ctx)
	case "clickhouse:migrate:status":
		var n int
		n, e = c.p.Migrations.Status(ctx)
		out.Linef("%d of %d applied", n, len(c.p.Migrations.Plan))
	}
	if e != nil {
		return errors.New("ClickHouse command failed. Check access and reconcile migration history before retrying")
	}
	out.Line("OK")
	return nil
}
