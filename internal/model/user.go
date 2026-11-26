package model

import "time"

const (
	RoleAdmin  = "admin"
	RoleMember = "member"
)

// User represents the internal/database model for an application user.
type User struct {
	ID           string    `bson:"_id,omitempty"`
	Email        string    `bson:"email"`
	FullName     string    `bson:"fullName"`
	PasswordHash string    `bson:"passwordHash"`
	Role         string    `bson:"role"`
	IsActive     bool      `bson:"isActive"`
	CreatedAt    time.Time `bson:"createdAt"`
	UpdatedAt    time.Time `bson:"updatedAt"`
}
