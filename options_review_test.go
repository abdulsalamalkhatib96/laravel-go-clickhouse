package clickhouse

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestTransportAndObserverContract(t *testing.T) {
	p := Pool{Address: "example.test:9440", Database: "reports", Username: "fixture_account", Password: "fixture_password", TLS: true, Roots: x509.NewCertPool()}
	o, _, err := p.options()
	if err != nil || o.TLS == nil || o.TLS.RootCAs == p.Roots || o.TLS.ServerName != "example.test" || o.TLS.InsecureSkipVerify || o.TLS.MinVersion < tls.VersionTLS12 {
		t.Fatal("TLS configuration mismatch")
	}
	encoded, err := json.Marshal(Config{"reports": p})
	if err != nil {
		t.Fatal(err)
	}
	out := string(encoded) + fmt.Sprintf("%v %+v %#v", p, p, p)
	if strings.Contains(out, "fixture_") {
		t.Fatal("credentials in diagnostics")
	}
	m := &Manager{}
	conn := &Connection{owner: m, name: "report", timeout: time.Second, limits: Limits{ReadRows: 200, Seconds: 2}}
	var observed Event
	parent, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	ctx, done, err := conn.start(WithOptions(parent, Options{Limits: Limits{ReadRows: 500, Seconds: 1}, Observe: func(e Event) { observed = e }}), "query")
	if err != nil {
		t.Fatal(err)
	}
	d, _ := ctx.Deadline()
	upper, _ := parent.Deadline()
	if d.After(upper) {
		t.Fatal("parent deadline relaxed")
	}
	done(ErrColumns, 0)
	if ctx.Err() == nil || !observed.Failed || observed.Pool != "report" || observed.ID == "" {
		t.Fatal("missing diagnostic or cancellation")
	}
}
