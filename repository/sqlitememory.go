package repository

import (
	"database/sql"

	"log"

	_ "github.com/mattn/go-sqlite3"
)

type SqlRepository struct {
	db     *sql.DB
	nextID int
}

func NewSqlRepository(db *sql.DB) *SqlRepository {
	return &SqlRepository{
		db:     db,
		nextID: 1,
	}
}

func Connect() *sql.DB {

	db, err := sql.Open("sqlite3", "repository/todos.db")

	if err != nil {
		log.Printf("Couldn;t connect to database: %v", err)
		return nil
	}
	defer db.Close()
	return db
}
