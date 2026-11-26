package user

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"rtc-log-analyzer/internal/model"
)

type Repository interface {
	FindByID(ctx context.Context, id string) (*model.User, error)
	List(ctx context.Context, limit, offset int64) ([]model.User, int64, error)
	Update(ctx context.Context, user *model.User) error
	Delete(ctx context.Context, id string) error
}

type mongoRepo struct {
	coll *mongo.Collection
	log  *slog.Logger
}

func NewRepository(db *mongo.Database, log *slog.Logger) Repository {
	return &mongoRepo{
		coll: db.Collection("users"),
		log:  log,
	}
}

func (r *mongoRepo) FindByID(ctx context.Context, id string) (*model.User, error) {
	var u model.User
	if err := r.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&u); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, model.ErrNotFound
		}
		r.log.Error("failed to find user", "userId", id, "error", err)
		return nil, fmt.Errorf("find user by id: %w", err)
	}
	return &u, nil
}

func (r *mongoRepo) List(ctx context.Context, limit, offset int64) ([]model.User, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	total, err := r.coll.CountDocuments(ctx, bson.M{})
	if err != nil {
		r.log.Error("failed to count users", "error", err)
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	opts := options.Find().
		SetLimit(limit).
		SetSkip(offset).
		SetSort(bson.D{{Key: "createdAt", Value: -1}})

	cursor, err := r.coll.Find(ctx, bson.M{}, opts)
	if err != nil {
		r.log.Error("failed to list users", "error", err)
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	defer cursor.Close(ctx)

	var users []model.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, 0, fmt.Errorf("decode users: %w", err)
	}
	if users == nil {
		users = []model.User{}
	}
	return users, total, nil
}

func (r *mongoRepo) Update(ctx context.Context, u *model.User) error {
	u.UpdatedAt = time.Now().UTC()
	res, err := r.coll.UpdateOne(ctx, bson.M{"_id": u.ID}, bson.M{
		"$set": bson.M{
			"fullName":  u.FullName,
			"role":      u.Role,
			"isActive":  u.IsActive,
			"updatedAt": u.UpdatedAt,
		},
	})
	if err != nil {
		r.log.Error("failed to update user", "userId", u.ID, "error", err)
		return fmt.Errorf("update user: %w", err)
	}
	if res.MatchedCount == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *mongoRepo) Delete(ctx context.Context, id string) error {
	res, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		r.log.Error("failed to delete user", "userId", id, "error", err)
		return fmt.Errorf("delete user: %w", err)
	}
	if res.DeletedCount == 0 {
		return model.ErrNotFound
	}
	return nil
}
