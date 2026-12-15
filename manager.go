package clickhouse

import (
	"context"
	"errors"
	ch "github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"sync"
	"sync/atomic"
	"time"
)

var (
	ErrClosed         = errors.New("ClickHouse manager closed")
	ErrConnection     = errors.New("unknown ClickHouse connection")
	ErrOutcomeUnknown = errors.New("write outcome unknown: reconcile before retry")
)

type Manager struct {
	pools  map[string]*Connection
	closed atomic.Bool
	once   sync.Once
	err    error
}
type Connection struct {
	db             driver.Conn
	owner          *Manager
	name, database string
	timeout        time.Duration
	limits         Limits
}

func NewManager(cfg Config) (*Manager, error) {
	if len(cfg) == 0 {
		return nil, ErrConfig
	}
	m := &Manager{pools: make(map[string]*Connection)}
	for name, p := range cfg {
		o, v, e := p.options()
		if e != nil || !identifier.MatchString(name) {
			return nil, errors.Join(ErrConfig, m.Close())
		}
		db, e := ch.Open(o)
		if e != nil {
			return nil, errors.Join(e, m.Close())
		}
		m.pools[name] = &Connection{db, m, name, v.Database, v.QueryTimeout, v.Limits}
	}
	return m, nil
}
func (m *Manager) Connection(name string) (*Connection, error) {
	if m.closed.Load() {
		return nil, ErrClosed
	}
	c, ok := m.pools[name]
	if !ok {
		return nil, ErrConnection
	}
	return c, nil
}
func (m *Manager) Ping(ctx context.Context) error {
	for _, c := range m.pools {
		if e := c.Ping(ctx); e != nil {
			return e
		}
	}
	return nil
}
func (m *Manager) Close() error {
	m.once.Do(func() {
		m.closed.Store(true)
		for _, c := range m.pools {
			m.err = errors.Join(m.err, c.db.Close())
		}
	})
	return m.err
}
func (c *Connection) Database() string { return c.database }

// Native borrows the pool. Never close it. Wrapper limits and diagnostics can be bypassed.
func (c *Connection) Native() (driver.Conn, error) {
	if c.owner.closed.Load() {
		return nil, ErrClosed
	}
	return c.db, nil
}
