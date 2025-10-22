package database

import "context"

// Plugin defines the database plugin interface
type Plugin interface {
	Connect(ctx context.Context) error
	Disconnect(ctx context.Context) error
	Ping(ctx context.Context) error
	GetType() string
}

// SQLPlugin extends Plugin for SQL databases
type SQLPlugin interface {
	Plugin
	Exec(ctx context.Context, query string, args ...interface{}) error
	Query(ctx context.Context, query string, args ...interface{}) (interface{}, error)
	BeginTx(ctx context.Context) (interface{}, error)
}

// NoSQLPlugin extends Plugin for NoSQL databases
type NoSQLPlugin interface {
	Plugin
	Insert(ctx context.Context, collection string, doc interface{}) error
	Find(ctx context.Context, collection string, filter interface{}) (interface{}, error)
	Update(ctx context.Context, collection string, filter interface{}, update interface{}) error
	Delete(ctx context.Context, collection string, filter interface{}) error
}
