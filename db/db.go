package db

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"time"

	_ "github.com/lib/pq"
)

// DB is the shared database handle for the application.
var DB *sql.DB

// InitDB opens a connection to Postgres using environment variables.
// Environment variables (with sensible defaults):
// DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME, DB_SSLMODE
func InitDB() error {
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost"
	}
	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "5432"
	}
	user := os.Getenv("DB_USER")
	if user == "" {
		user = "postgres"
	}
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	if dbname == "" {
		dbname = "eventdb"
	}
	sslmode := os.Getenv("DB_SSLMODE")
	if sslmode == "" {
		sslmode = "disable"
	}
	fmt.Println("Connecting to database...")
	// Note: Avoid printing DB_PASSWORD for security reasons
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s", host, port, user, password, dbname, sslmode)
	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		return err
	}
	// Configure connection pool from environment variables (optional)
	// DB_MAX_OPEN_CONNS, DB_MAX_IDLE_CONNS, DB_CONN_MAX_LIFETIME
	if v := os.Getenv("DB_MAX_OPEN_CONNS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			DB.SetMaxOpenConns(n)
		}
	} else {
		DB.SetMaxOpenConns(25) // sensible default
	}
	if v := os.Getenv("DB_MAX_IDLE_CONNS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			DB.SetMaxIdleConns(n)
		}
	} else {
		DB.SetMaxIdleConns(5)
	}
	if v := os.Getenv("DB_CONN_MAX_LIFETIME"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			DB.SetConnMaxLifetime(d)
		}
	} else {
		DB.SetConnMaxLifetime(5 * time.Minute)
	}
	if err = DB.Ping(); err != nil {
		return err
	}
	return nil
}

// Close closes the DB connection.
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// Migrate creates the events table if it doesn't exist.
func Migrate() error {
	createUsersTable := `CREATE TABLE IF NOT EXISTS users (
        id SERIAL PRIMARY KEY,
        email TEXT NOT NULL UNIQUE,
        password TEXT NOT NULL
    );`

	_, err := DB.Exec(createUsersTable)
	if err != nil {
		return err
	}

	createEventsTable := `CREATE TABLE IF NOT EXISTS events (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		date_time TIMESTAMPTZ NOT NULL,
		description TEXT NOT NULL,
		location TEXT NOT NULL,
		user_id INTEGER NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);`
	_, err = DB.Exec(createEventsTable)
	if err != nil {
		return err
	}

	createRegistrationsTable := `CREATE TABLE IF NOT EXISTS registrations (
		id SERIAL PRIMARY KEY,
		user_id INTEGER NOT NULL,
		event_id INTEGER NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id),
		FOREIGN KEY (event_id) REFERENCES events(id)
	);`
	_, err = DB.Exec(createRegistrationsTable)
	if err != nil {
		return err
	}
	return nil
}
