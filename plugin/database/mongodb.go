package database

import (
	"context"
	"fmt"

	"github.com/wayar/golang-monorepo-multiservice-starter/lib/config"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDBPlugin implements NoSQLPlugin for MongoDB
type MongoDBPlugin struct {
	client   *mongo.Client
	database *mongo.Database
	config   config.MongoDBConfig
}

// NewMongoDB creates a new MongoDB plugin instance
func NewMongoDB(cfg config.MongoDBConfig) *MongoDBPlugin {
	return &MongoDBPlugin{
		config: cfg,
	}
}

func (m *MongoDBPlugin) Connect(ctx context.Context) error {
	clientOptions := options.Client().ApplyURI(m.config.URI)
	
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return fmt.Errorf("failed to connect to mongodb: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		return fmt.Errorf("failed to ping mongodb: %w", err)
	}

	m.client = client
	m.database = client.Database(m.config.Database)
	return nil
}

func (m *MongoDBPlugin) Disconnect(ctx context.Context) error {
	if m.client != nil {
		return m.client.Disconnect(ctx)
	}
	return nil
}

func (m *MongoDBPlugin) Ping(ctx context.Context) error {
	if m.client == nil {
		return fmt.Errorf("database not connected")
	}
	return m.client.Ping(ctx, nil)
}

func (m *MongoDBPlugin) GetType() string {
	return "mongodb"
}

func (m *MongoDBPlugin) Insert(ctx context.Context, collection string, doc interface{}) error {
	_, err := m.database.Collection(collection).InsertOne(ctx, doc)
	return err
}

func (m *MongoDBPlugin) Find(ctx context.Context, collection string, filter interface{}) (interface{}, error) {
	cursor, err := m.database.Collection(collection).Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	return cursor, nil
}

func (m *MongoDBPlugin) Update(ctx context.Context, collection string, filter interface{}, update interface{}) error {
	_, err := m.database.Collection(collection).UpdateOne(ctx, filter, update)
	return err
}

func (m *MongoDBPlugin) Delete(ctx context.Context, collection string, filter interface{}) error {
	_, err := m.database.Collection(collection).DeleteOne(ctx, filter)
	return err
}

// GetDatabase returns the underlying mongo.Database instance
func (m *MongoDBPlugin) GetDatabase() *mongo.Database {
	return m.database
}
