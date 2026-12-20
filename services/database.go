// functions for database-related common functions

package services

import (
	"fmt"
	"time"
	"log"
	"database/sql"
	_ "modernc.org/sqlite"
)

// create a new database for the system
func DatabaseNew(path string) (*sql.DB, error) {
	var err error
	var db *sql.DB
	dsn := fmt.Sprintf("%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", path)

	db, err = sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)

	// check if server works or nah
	err = db.Ping()
	if err != nil {
		return nil, err
	}

	// create tables
	DatabaseExec(db, "CREATE TABLE IF NOT EXISTS users (username TEXT, access INT, password TEXT);")
	DatabaseExec(db, "CREATE TABLE IF NOT EXISTS logs (time DATETIME, type INT, details TEXT);")

	return db, nil
}

// execute a query that doesnt return something to the database
func DatabaseExec(db *sql.DB, query string) error {
	_, err := db.Exec(query)
	if err != nil {
		log.Fatalf("error executing into database: %v", err)
	}

	return nil
}