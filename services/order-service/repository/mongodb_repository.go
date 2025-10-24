package repository

import (
	"context"
	"fmt"

	"github.com/wayar/golang-monorepo-multiservice-starter/plugin/database"
	"github.com/wayar/golang-monorepo-multiservice-starter/services/order-service/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const ordersCollection = "orders"

// MongoDBOrderRepository implements OrderRepository for MongoDB
type MongoDBOrderRepository struct {
	db *mongo.Database
}

// NewMongoDBOrderRepository creates a new MongoDB order repository
func NewMongoDBOrderRepository(dbPlugin *database.MongoDBPlugin) *MongoDBOrderRepository {
	return &MongoDBOrderRepository{
		db: dbPlugin.GetDatabase(),
	}
}

func (r *MongoDBOrderRepository) Create(ctx context.Context, order *domain.Order) error {
	_, err := r.db.Collection(ordersCollection).InsertOne(ctx, order)
	if err != nil {
		return fmt.Errorf("failed to insert order: %w", err)
	}
	return nil
}

func (r *MongoDBOrderRepository) GetByID(ctx context.Context, id string) (*domain.Order, error) {
	var order domain.Order
	err := r.db.Collection(ordersCollection).FindOne(ctx, bson.M{"id": id}).Decode(&order)
	if err == mongo.ErrNoDocuments {
		return nil, fmt.Errorf("order not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	return &order, nil
}

func (r *MongoDBOrderRepository) GetByUserID(ctx context.Context, userID string) ([]*domain.Order, error) {
	cursor, err := r.db.Collection(ordersCollection).Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, fmt.Errorf("failed to find orders: %w", err)
	}
	defer cursor.Close(ctx)

	var orders []*domain.Order
	if err := cursor.All(ctx, &orders); err != nil {
		return nil, fmt.Errorf("failed to decode orders: %w", err)
	}

	return orders, nil
}

func (r *MongoDBOrderRepository) UpdateStatus(ctx context.Context, id string, status domain.OrderStatus) error {
	update := bson.M{
		"$set": bson.M{
			"status": status,
		},
	}

	result, err := r.db.Collection(ordersCollection).UpdateOne(ctx, bson.M{"id": id}, update)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("order not found")
	}

	return nil
}

func (r *MongoDBOrderRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Collection(ordersCollection).DeleteOne(ctx, bson.M{"id": id})
	if err != nil {
		return fmt.Errorf("failed to delete order: %w", err)
	}
	return nil
}
