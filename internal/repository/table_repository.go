package repository

import (
	"context"
	"fmt"

	"test_auth/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type TableRepository struct {
	client     *mongo.Client
	database   string
	collection string
}

func NewTableRepository(client *mongo.Client, database string) *TableRepository {
	repo := &TableRepository{
		client:     client,
		database:   database,
		collection: "table_rows",
	}

	repo.createIndexes()

	return repo
}

func (r *TableRepository) createIndexes() {
	collection := r.client.Database(r.database).Collection(r.collection)
	indexModel := mongo.IndexModel{
		Keys: bson.D{{Key: "table_id", Value: 1}},
	}

	collection.Indexes().CreateOne(context.Background(), indexModel)
	compoundIndexModel := mongo.IndexModel{
		Keys: bson.D{
			{Key: "table_id", Value: 1},
			{Key: "row_id", Value: 1},
		},
		Options: options.Index().SetUnique(true),
	}

	collection.Indexes().CreateOne(context.Background(), compoundIndexModel)
}

func (r *TableRepository) CreateRow(ctx context.Context, tableRow *models.TableRow) error {
	collection := r.client.Database(r.database).Collection(r.collection)

	_, err := collection.InsertOne(ctx, tableRow)
	if err != nil {
		return fmt.Errorf("failed to create row: %w", err)
	}

	return nil
}

func (r *TableRepository) GetRows(ctx context.Context, tableID string) ([]models.TableRow, error) {
	collection := r.client.Database(r.database).Collection(r.collection)

	filter := bson.M{"table_id": tableID}
	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to find rows: %w", err)
	}
	defer cursor.Close(ctx)

	var rows []models.TableRow
	if err := cursor.All(ctx, &rows); err != nil {
		return nil, fmt.Errorf("failed to decode rows: %w", err)
	}

	return rows, nil
}

func (r *TableRepository) GetRow(ctx context.Context, tableID, rowID string) (*models.TableRow, error) {
	collection := r.client.Database(r.database).Collection(r.collection)

	filter := bson.M{
		"table_id": tableID,
		"row_id":   rowID,
	}

	var row models.TableRow
	err := collection.FindOne(ctx, filter).Decode(&row)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("row not found")
		}
		return nil, fmt.Errorf("failed to get row: %w", err)
	}

	return &row, nil
}

func (r *TableRepository) UpdateRow(ctx context.Context, tableID, rowID string, data map[string]interface{}) error {
	collection := r.client.Database(r.database).Collection(r.collection)

	filter := bson.M{
		"table_id": tableID,
		"row_id":   rowID,
	}

	update := bson.M{
		"$set": bson.M{
			"data": data,
		},
	}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update row: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("row not found")
	}

	return nil
}

func (r *TableRepository) DeleteRow(ctx context.Context, tableID, rowID string) error {
	collection := r.client.Database(r.database).Collection(r.collection)

	filter := bson.M{
		"table_id": tableID,
		"row_id":   rowID,
	}

	result, err := collection.DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to delete row: %w", err)
	}

	if result.DeletedCount == 0 {
		return fmt.Errorf("row not found")
	}

	return nil
}

func (r *TableRepository) RowExists(ctx context.Context, tableID, rowID string) (bool, error) {
	collection := r.client.Database(r.database).Collection(r.collection)

	filter := bson.M{
		"table_id": tableID,
		"row_id":   rowID,
	}

	count, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return false, fmt.Errorf("failed to check row existence: %w", err)
	}

	return count > 0, nil
}

func (r *TableRepository) TableExists(ctx context.Context, tableID string) (bool, error) {
	collection := r.client.Database(r.database).Collection(r.collection)

	filter := bson.M{"table_id": tableID}

	count, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return false, fmt.Errorf("failed to check table existence: %w", err)
	}

	return count > 0, nil
}
