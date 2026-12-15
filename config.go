// Package clickhouse provides named pools for analytical workloads.
package clickhouse

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	ch "github.com/ClickHouse/clickhouse-go/v2"
	"net"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var ErrConfig = errors.New("invalid ClickHouse configuration")
var identifier = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_]{0,62}$")

type Config map[string]Pool
type Pool struct {
	Address, Database, Username, Password, Protocol, Application, Compression string
	TLS                                                                       bool
	Roots                                                                     *x509.CertPool
	DialTimeout, QueryTimeout, Lifetime                                       time.Duration
	MaxOpen, MaxIdle                                                          int
	Limits                                                                    Limits
}

func (p Pool) String() string               { return "ClickHouse pool [redacted]" }
func (p Pool) GoString() string             { return p.String() }
func (p Pool) MarshalJSON() ([]byte, error) { return []byte(`"[redacted]"`), nil }

func FromEnv() (Pool, error) {
	return ParseURL(os.Getenv("CLICKHOUSE_URL"), os.Getenv("CLICKHOUSE_PROTOCOL"))
}
func ParseURL(raw, protocol string) (Pool, error) {
	u, e := url.Parse(raw)
	if e != nil || u.Hostname() == "" || u.ForceQuery || u.RawQuery != "" || strings.Contains(raw, "#") {
		return Pool{}, ErrConfig
	}
	p := Pool{Address: u.Host, Database: strings.TrimPrefix(u.Path, "/"), Username: u.User.Username()}
	p.Password, _ = u.User.Password()
	switch u.Scheme {
	case "clickhouse", "clickhouses":
		p.Protocol = "native"
		p.TLS = u.Scheme == "clickhouses"
	case "http", "https":
		p.Protocol = "http"
		p.TLS = u.Scheme == "https"
	default:
		return Pool{}, ErrConfig
	}
	if protocol != "" && protocol != p.Protocol {
		return Pool{}, ErrConfig
	}
	if _, _, e = p.options(); e != nil {
		return Pool{}, e
	}
	return p, nil
}
func (p Pool) options() (*ch.Options, Pool, error) {
	host, port, e := net.SplitHostPort(p.Address)
	n, pe := strconv.ParseUint(port, 10, 16)
	if e != nil || pe != nil || n == 0 || host == "" || (!p.TLS && host != "localhost" && !net.ParseIP(host).IsLoopback()) || !identifier.MatchString(p.Database) {
		return nil, p, ErrConfig
	}
	if p.Application == "" {
		p.Application = "laravel_go_clickhouse"
	}
	if !identifier.MatchString(p.Application) {
		return nil, p, ErrConfig
	}
	if p.Username == "" {
		p.Username = "default"
	}
	if p.MaxOpen == 0 {
		p.MaxOpen = 10
	}
	if p.MaxIdle == 0 {
		p.MaxIdle = min(4, p.MaxOpen)
	}
	if p.DialTimeout == 0 {
		p.DialTimeout = 5 * time.Second
	}
	if p.QueryTimeout == 0 {
		p.QueryTimeout = 30 * time.Second
	}
	if p.Lifetime == 0 {
		p.Lifetime = time.Hour
	}
	if p.MaxOpen < 1 || p.MaxIdle < 1 || p.MaxIdle > p.MaxOpen || p.QueryTimeout < 0 || p.DialTimeout < 0 || p.Lifetime < 0 {
		return nil, p, ErrConfig
	}
	p.Limits = p.Limits.defaults(Limits{1 << 30, 100000000, 1 << 32, 100000, 64 << 20, 30})
	o := &ch.Options{Addr: []string{p.Address}, Auth: ch.Auth{Database: p.Database, Username: p.Username, Password: p.Password}, MaxOpenConns: p.MaxOpen, MaxIdleConns: p.MaxIdle, ConnMaxLifetime: p.Lifetime, DialTimeout: p.DialTimeout, ReadTimeout: p.QueryTimeout, Settings: p.Limits.settings()}
	o.ClientInfo.Products = append(o.ClientInfo.Products, struct{ Name, Version string }{p.Application, "dev"})
	switch p.Protocol {
	case "", "native":
		o.Protocol = ch.Native
	case "http":
		o.Protocol = ch.HTTP
	default:
		return nil, p, ErrConfig
	}
	if p.TLS {
		o.TLS = &tls.Config{MinVersion: tls.VersionTLS12, ServerName: host}
		if p.Roots != nil {
			o.TLS.RootCAs = p.Roots.Clone()
		}
	}
	switch p.Compression {
	case "", "none":
	case "lz4":
		o.Compression = &ch.Compression{Method: ch.CompressionLZ4}
	case "zstd":
		o.Compression = &ch.Compression{Method: ch.CompressionZSTD}
	default:
		return nil, p, ErrConfig
	}
	return o, p, nil
}

// ParseHTTPFixture accepts a test service URL with exactly one database
// parameter. Production ParseURL retains its no-query-parameters contract.
func ParseHTTPFixture(raw string) (Pool, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Path != "/" || u.RawPath != "" || strings.Contains(raw, "#") {
		return Pool{}, ErrConfig
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || len(q) != 1 || len(q["database"]) != 1 || !identifier.MatchString(q.Get("database")) {
		return Pool{}, ErrConfig
	}
	u.Path = "/" + q.Get("database")
	u.RawQuery = ""
	return ParseURL(u.String(), "http")
}
