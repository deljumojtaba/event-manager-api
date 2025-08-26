package models

import (
	"context"
	"database/sql"
	"time"
)

// Event represents the domain entity
type Event struct {
	ID          int       `json:"id"`
	Name        string    `json:"name" validate:"required"`
	DateTime    time.Time `json:"date_time" validate:"required"`
	Description string    `json:"description" validate:"required"`
	Location    string    `json:"location" validate:"required"`
	UserID      int       `json:"user_id"`
}

// EventRepository defines the database operations for Event
type EventRepository struct {
	db *sql.DB
}

// NewEventRepository acts as the constructor for EventRepository
func NewEventRepository(db *sql.DB) *EventRepository {
	if db == nil {
		panic("database instance cannot be nil")
	}
	return &EventRepository{db: db}
}

// Save inserts a new event into the database
func (r *EventRepository) Save(e *Event) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		INSERT INTO events (name, date_time, description, location, user_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	return r.db.QueryRowContext(ctx,
		query, e.Name, e.DateTime, e.Description, e.Location, e.UserID).Scan(&e.ID)
}

// GetAll retrieves all events from the database
func (r *EventRepository) GetAll() ([]Event, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		SELECT id, name, date_time, description, location, user_id
		FROM events
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []Event
	for rows.Next() {
		var ev Event
		var dt sql.NullTime
		if err := rows.Scan(&ev.ID, &ev.Name, &dt, &ev.Description, &ev.Location, &ev.UserID); err != nil {
			return nil, err
		}
		if dt.Valid {
			ev.DateTime = dt.Time
		}
		events = append(events, ev)
	}

	return events, rows.Err()
}

// GetByID retrieves a single event by ID
func (r *EventRepository) GetByID(id int) (*Event, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		SELECT id, name, date_time, description, location, user_id
		FROM events
		WHERE id = $1
	`

	var ev Event
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&ev.ID, &ev.Name, &ev.DateTime, &ev.Description, &ev.Location, &ev.UserID)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &ev, nil
}

// Update modifies an existing event
func (r *EventRepository) Update(e *Event) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		UPDATE events
		SET name = $1, date_time = $2, description = $3, location = $4, user_id = $5
		WHERE id = $6
	`

	_, err := r.db.ExecContext(ctx, query,
		e.Name, e.DateTime, e.Description, e.Location, e.UserID, e.ID)

	return err
}

// Delete removes an event by ID
func (r *EventRepository) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		DELETE FROM events
		WHERE id = $1
	`

	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *EventRepository) RegisterUserForEvent(userID, eventID int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		INSERT INTO registrations (user_id, event_id)
		VALUES ($1, $2)
	`

	_, err := r.db.ExecContext(ctx, query, userID, eventID)
	return err
}

func (r *EventRepository) UnregisterUserFromEvent(userID, eventID int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		DELETE FROM registrations
		WHERE user_id = $1 AND event_id = $2
	`

	_, err := r.db.ExecContext(ctx, query, userID, eventID)
	return err
}

func (r *EventRepository) GetEventAttendees(eventID int) ([]User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		SELECT u.id, u.email
		FROM users u
		JOIN registrations r ON u.id = r.user_id
		WHERE r.event_id = $1
	`

	rows, err := r.db.QueryContext(ctx, query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var attendees []User
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Email); err != nil {
			return nil, err
		}
		attendees = append(attendees, user)
	}

	return attendees, rows.Err()
}
