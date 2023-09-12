package models

import (
	"database/sql"
	"log"
	"time"
)

// Snippet holds the data for an individual snippet.
type Snippet struct {
	ID      int
	Title   string
	Content string
	Created time.Time
	Expires time.Time
}

// SnippetModel type wraps a sql.DB connection pool.
type SnippetModel struct {
	DB *sql.DB
}

// Insert will insert a new snippet into the database.
func (m *SnippetModel) Insert(title string, content string, expires int) (int, error) {
	stmt := `INSERT INTO snippets (title, content, created, expires)
			VALUES($1, $2, CURRENT_TIMESTAMP at time zone 'utc', 
			       CURRENT_TIMESTAMP at time zone 'utc' + INTERVAL '1 DAY' * $3) RETURNING id`

	var lastInsertID int
	err := m.DB.QueryRow(stmt, title, content, expires).Scan(&lastInsertID)
	if err != nil {
		log.Fatal(err)
	}

	return lastInsertID, nil
}

// Get will return a specific snippet based on its id.
func (m *SnippetModel) Get(id int) (*Snippet, error) {
	return nil, nil
}

// Latest will return the 10 most recently created snippets.
func (m *SnippetModel) Latest() ([]*Snippet, error) {
	return nil, nil
}
