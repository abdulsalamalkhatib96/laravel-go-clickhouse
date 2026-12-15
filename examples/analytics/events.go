package analytics

import (
	"context"
	"errors"
	ch "github.com/abdulsalamalkhatib96/laravel-go-clickhouse"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"regexp"
	"time"
)

const Create = `CREATE TABLE wager_events (
event_id UUID, game_id UInt64, currency LowCardinality(String),
amount Decimal(20,6), occurred_at DateTime64(3,'UTC'), ingested_at DateTime64(3,'UTC')
) ENGINE=MergeTree PARTITION BY toYYYYMM(occurred_at)
ORDER BY (game_id,currency,occurred_at,event_id)`

type Event struct {
	ID                 uuid.UUID
	Game               uint64
	Currency, Amount   string
	Occurred, Ingested time.Time
}

var amount = regexp.MustCompile("^-?[0-9]{1,14}([.][0-9]{1,6})?$")
var currency = regexp.MustCompile("^[A-Z]{3}$")
var ErrEvent = errors.New("invalid event or precision")

func Money(s string) (decimal.Decimal, error) {
	if !amount.MatchString(s) {
		return decimal.Zero, ErrEvent
	}
	return decimal.NewFromString(s)
}
func valid(t time.Time) bool {
	return t.UTC().Year() >= 1900 && t.UTC().Year() <= 2299 && t.Nanosecond()%1000000 == 0
}
func Insert(ctx context.Context, c *ch.Connection, events []Event) error {
	if len(events) == 0 {
		return nil
	}
	b, e := c.Batch(ctx, "INSERT INTO wager_events (event_id,game_id,currency,amount,occurred_at,ingested_at)")
	if e != nil {
		return e
	}
	defer b.Close()
	for _, v := range events {
		d, e := Money(v.Amount)
		if e != nil || v.ID == uuid.Nil || !currency.MatchString(v.Currency) || !valid(v.Occurred) || !valid(v.Ingested) {
			return ErrEvent
		}
		if e = b.Append(v.ID, v.Game, v.Currency, d, v.Occurred.UTC(), v.Ingested.UTC()); e != nil {
			return e
		}
	}
	return b.Send()
}

// Previous returns the prior complete local day or Monday-based week in UTC.
func Previous(now time.Time, loc *time.Location, week bool) (time.Time, time.Time) {
	t := now.In(loc)
	end := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	days := 1
	if week {
		end = end.AddDate(0, 0, -(int(t.Weekday())+6)%7)
		days = 7
	}
	return end.AddDate(0, 0, -days).UTC(), end.UTC()
}

const Hourly = `SELECT toStartOfHour(occurred_at) AS hour, game_id, currency, sum(amount) AS total
FROM wager_events WHERE occurred_at >= ? AND occurred_at < ?
GROUP BY hour, game_id, currency ORDER BY hour, game_id, currency`
const Rankings = `SELECT game_id, sum(amount) AS total FROM wager_events
WHERE occurred_at >= ? AND occurred_at < ? AND currency = ?
GROUP BY game_id ORDER BY total DESC, game_id ASC LIMIT 100`
const NextPage = `SELECT occurred_at,event_id,amount FROM wager_events
WHERE game_id=? AND currency=? AND (occurred_at,event_id) > (?,?)
ORDER BY occurred_at,event_id LIMIT 500`
