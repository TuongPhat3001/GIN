package album

import (
	"context"
	db "server4/internal/database"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Album struct {
	ID      string  `json:"id" bson:"id"`
	Title   string  `json:"title" bson:"title"`
	Artist  string  `json:"artist" bson:"artist"`
	Price   float64 `json:"price" bson:"price"`
	OwnerID string  `json:"owner_id" bson:"owner_id"`
}

func GetAll() ([]Album, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cur, err := db.DB.Collection("albums").Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var result []Album
	if err := cur.All(ctx, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func GetByID(id string) (*Album, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var a Album
	err := db.DB.Collection("albums").FindOne(ctx, bson.M{"id": id}).Decode(&a)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

func Create(a Album) (Album, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := db.DB.Collection("albums").InsertOne(ctx, a)
	return a, err
}

func Update(id string, updated Album) (*Album, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := db.DB.Collection("albums").UpdateOne(
		ctx,
		bson.M{"id": id},
		bson.M{"$set": updated},
	)
	if err != nil {
		return nil, false, err
	}
	if res.MatchedCount == 0 {
		return nil, false, nil
	}

	a, err := GetByID(id)
	if err != nil {
		return nil, false, err
	}
	if a == nil {
		return nil, false, nil
	}
	return a, true, nil
}

func Delete(id string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := db.DB.Collection("albums").DeleteOne(ctx, bson.M{"id": id})
	if err != nil {
		return false, err
	}
	return res.DeletedCount > 0, nil
}
