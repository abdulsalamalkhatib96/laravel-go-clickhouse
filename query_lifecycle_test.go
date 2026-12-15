package clickhouse

import (
	"errors"
	"testing"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

type failedScanRows struct {
	driver.Rows
	failure error
	closes  int
}

func (s *failedScanRows) Scan(...any) error { return s.failure }
func (s *failedScanRows) Err() error        { return nil }
func (s *failedScanRows) Close() error      { s.closes++; return nil }
func TestObserverTracksFailedScan(t *testing.T) {
	failure := errors.New("unsupported destination")
	raw := &failedScanRows{failure: failure}
	calls := 0
	r := &rows{Rows: raw, end: func(err error, _ uint64) {
		calls++
		if !errors.Is(err, failure) {
			t.Error("observer lost scan error")
		}
	}}
	if !errors.Is(r.Scan(new(int)), failure) {
		t.Fatal("expected scan error")
	}
	if r.Close() != nil || r.Close() != nil || raw.closes != 1 || calls != 1 {
		t.Fatal("unexpected close contract")
	}
}
