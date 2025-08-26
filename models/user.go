package models

import (
	"context"
	"database/sql"
	"time"
)

// User represents a user in the system.
type User struct {
	ID       int    `json:"id"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"-" validate:"required"`
}

// UserRepository handles user persistence
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository constructs a new repository
func NewUserRepository(db *sql.DB) *UserRepository {
	if db == nil {
		panic("database instance cannot be nil")
	}
	return &UserRepository{db: db}
}

// CreateUser inserts a new user and sets its ID
func (r *UserRepository) CreateUser(u *User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	query := `INSERT INTO users (email, password) VALUES ($1, $2) RETURNING id`
	return r.db.QueryRowContext(ctx, query, u.Email, u.Password).Scan(&u.ID)
}

// GetUserByID returns a user by id
func (r *UserRepository) GetUserByID(id int) (*User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var u User
	query := `SELECT id, email, password FROM users WHERE id = $1`
	err := r.db.QueryRowContext(ctx, query, id).Scan(&u.ID, &u.Email, &u.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

// GetUserByEmail returns a user by email
func (r *UserRepository) GetUserByEmail(email string) (*User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var u User
	query := `SELECT id, email, password FROM users WHERE email = $1`
	err := r.db.QueryRowContext(ctx, query, email).Scan(&u.ID, &u.Email, &u.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

// UpdateUser updates user fields
func (r *UserRepository) UpdateUser(u *User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `UPDATE users SET email = $1, password = $2, updated_at = NOW() WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, u.Email, u.Password, u.ID)
	return err
}

// DeleteUser removes a user by id
func (r *UserRepository) DeleteUser(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, id)
	return err
}
