package clickhouse

import (
	"context"
	"errors"
	"fmt"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"io"
	"strings"
	"testing"
)

func TestConfig(t *testing.T) {
	for _, raw := range []string{"ftp://localhost:9000/db", "clickhouse://remote:9000/db", "http://localhost:8123/db?skip_verify=1", "https://host:443/x%60", "clickhouse://localhost:9000/a%3Bdrop", "https://host:99999/db", "clickhouse://user:secret@%/db"} {
		if _, e := ParseURL(raw, ""); !errors.Is(e, ErrConfig) {
			t.Fatal("accepted invalid URL")
		}
	}
	p, e := ParseURL("clickhouses://usr:secret@db.example:9440/reports", "native")
	if e != nil {
		t.Fatal(e)
	}
	if strings.Contains(fmt.Sprintf("%v %+v %#v", p, p, p), "secret") {
		t.Fatal("leak")
	}
	o, _, e := p.options()
	if e != nil || o.TLS == nil || o.TLS.InsecureSkipVerify {
		t.Fatal("TLS")
	}
	if _, e := NewManager(Config{"invalid;": p}); !errors.Is(e, ErrConfig) {
		t.Fatal(e)
	}
	m, e := NewManager(Config{"a": p})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Connection("x"); !errors.Is(e, ErrConnection) {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if !errors.Is(m.Ping(ctx), context.Canceled) {
		t.Fatal("cancel")
	}
	if m.Close() != nil || m.Close() != nil {
		t.Fatal("close")
	}
}
func FuzzParseURL(f *testing.F) {
	f.Add("clickhouse://localhost:9000/default", "native")
	f.Fuzz(func(t *testing.T, s, p string) {
		v, e := ParseURL(s, p)
		if e == nil {
			if _, _, e = v.options(); e != nil {
				t.Fatal(e)
			}
		} else if e != ErrConfig {
			t.Fatal("unredacted error")
		}
	})
}

type interrupted struct {
	driver.Batch
	sends int
}

func (b *interrupted) Send() error { b.sends++; return io.ErrUnexpectedEOF }
func TestAmbiguous(t *testing.T) {
	raw := &interrupted{}
	b := Batch{ctx: t.Context(), raw: raw, end: func(error, uint64) {}}
	if e := b.Send(); !errors.Is(e, ErrOutcomeUnknown) || !errors.Is(e, io.ErrUnexpectedEOF) {
		t.Fatal(e)
	}
	if b.Send() != ErrBatchDone || b.Append() != ErrBatchDone || b.Abort() != ErrBatchDone || raw.sends != 1 {
		t.Fatal("batch reused")
	}
}
func TestLimits(t *testing.T) {
	l := Limits{Memory: 100, Seconds: 1}.defaults(Limits{Memory: 10, Seconds: 20, ResultBytes: 42})
	if l.Memory != 10 || l.Seconds != 1 || l.ResultBytes != 42 {
		t.Fatal(l)
	}
}

func TestFixtureEndpoint(t *testing.T) {
	const base = "http://fixture:pass%2Bword@127.0.0.1:8123/"
	p, e := ParseHTTPFixture(base + "?database=tc_demo")
	if e != nil || p.Database != "tc_demo" || p.Protocol != "http" || p.Password != "pass+word" || p.Username != "fixture" {
		t.Fatal("invalid fixture configuration")
	}
	for _, v := range []string{"?database=a&database=b", "?database=a&skip_verify=1", "?database=a#fragment", "?database=%2Fetc", "other?database=a", "?database="} {
		if _, e := ParseHTTPFixture(base + v); e != ErrConfig {
			t.Fatal(v)
		}
	}
	if _, e := ParseURL(base+"?database=a", "http"); e != ErrConfig {
		t.Fatal("production parser must remain strict")
	}
}
