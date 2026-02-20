package main

import (
	"database/sql"
	"time"
)

type URLMapping struct {
	ID          int       `json:"id"`
	OriginalURL string    `json:"original_url"`
	ShortCode   string    `json:"short_code"`
	Hits        int       `json:"hits"`
	CreatedAt   time.Time `json:"created_at"`
}

func InitDatabase() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./urls.db")
	if err != nil {
		return nil, err
	}

	// Create table if not exists
	query := `
	CREATE TABLE IF NOT EXISTS urls (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		original_url TEXT NOT NULL,
		short_code TEXT UNIQUE NOT NULL,
		hits INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_short_code ON urls(short_code);
	`

	_, err = db.Exec(query)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func SaveURL(db *sql.DB, originalURL, shortCode string) error {
	query := `INSERT INTO urls (original_url, short_code) VALUES (?, ?)`
	_, err := db.Exec(query, originalURL, shortCode)
	return err
}

func GetURL(db *sql.DB, shortCode string) (*URLMapping, error) {
	query := `SELECT id, original_url, short_code, hits, created_at FROM urls WHERE short_code = ?`
	
	var mapping URLMapping
	err := db.QueryRow(query, shortCode).Scan(
		&mapping.ID,
		&mapping.OriginalURL,
		&mapping.ShortCode,
		&mapping.Hits,
		&mapping.CreatedAt,
	)
	
	if err != nil {
		return nil, err
	}
	
	return &mapping, nil
}

func IncrementHits(db *sql.DB, shortCode string) error {
	query := `UPDATE urls SET hits = hits + 1 WHERE short_code = ?`
	_, err := db.Exec(query, shortCode)
	return err
}

func CheckCodeExists(db *sql.DB, shortCode string) bool {
	query := `SELECT COUNT(*) FROM urls WHERE short_code = ?`
	var count int
	db.QueryRow(query, shortCode).Scan(&count)
	return count > 0
}