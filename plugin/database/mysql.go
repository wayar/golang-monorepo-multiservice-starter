package database

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/wayar/golang-monorepo-multiservice-starter/lib/config"
)

// MySQLPlugin implements SQLPlugin for MySQL
type MySQLPlugin struct {
	db     *sql.DB
	config config.MySQLConfig
}

// NewMySQL creates a new MySQL plugin instance
func NewMySQL(cfg config.MySQLConfig) *MySQLPlugin {
	return &MySQLPlugin{
		config: cfg,
	}
}

func (m *MySQLPlugin) Connect(ctx context.Context) error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true",
		m.config.User,
		m.config.Password,
		m.config.Host,
		m.config.Port,
		m.config.Database,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("failed to open mysql connection: %w", err)
	}

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("failed to ping mysql: %w", err)
	}

	m.db = db
	return nil
}

func (m *MySQLPlugin) Disconnect(ctx context.Context) error {
	if m.db != nil {
		return m.db.Close()
	}
	return nil
}

func (m *MySQLPlugin) Ping(ctx context.Context) error {
	if m.db == nil {
		return fmt.Errorf("database not connected")
	}
	return m.db.PingContext(ctx)
}

func (m *MySQLPlugin) GetType() string {
	return "mysql"
}

func (m *MySQLPlugin) Exec(ctx context.Context, query string, args ...interface{}) error {
	_, err := m.db.ExecContext(ctx, query, args...)
	return err
}

func (m *MySQLPlugin) Query(ctx context.Context, query string, args ...interface{}) (interface{}, error) {
	return m.db.QueryContext(ctx, query, args...)
}

func (m *MySQLPlugin) BeginTx(ctx context.Context) (interface{}, error) {
	return m.db.BeginTx(ctx, nil)
}

// GetDB returns the underlying sql.DB instance
func (m *MySQLPlugin) GetDB() *sql.DB {
	return m.db
}
