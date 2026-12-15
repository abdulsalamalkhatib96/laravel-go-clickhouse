// Package outbox assumes the caller owns a durable lease and stable event IDs.
package outbox

import (
	"context"
	"errors"
	ch "github.com/abdulsalamalkhatib96/laravel-go-clickhouse"
	"github.com/abdulsalamalkhatib96/laravel-go-clickhouse/examples/analytics"
	"github.com/google/uuid"
)

// Deliver requires synchronous writes with the application's required durability.
// An error leaves the lease for reconciliation, never unconditional replay.
func Deliver(ctx context.Context, c *ch.Connection, events []analytics.Event, ack func(context.Context, []uuid.UUID) error) error {
	if len(events) == 0 {
		return nil
	}
	if e := analytics.Insert(ctx, c, events); e != nil {
		return e
	}
	ids := make([]uuid.UUID, len(events))
	for i, v := range events {
		ids[i] = v.ID
	}
	if e := ack(ctx, ids); e != nil {
		return errors.Join(ch.ErrOutcomeUnknown, e)
	}
	return nil
}
