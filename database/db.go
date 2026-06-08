package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() {
	var err error
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "host=localhost port=5432 user=postgres password=admin7841 dbname=quiz3_db sslmode=disable"
	}

	DB, err = sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Gagal koneksi ke database: ", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("Database tidak merespon: ", err)
	}

	fmt.Println("Berhasil terhubung ke database!")
	createTables()
}

func createTables() {
	queryCategories := `
	CREATE TABLE IF NOT EXISTS categories (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		created_by VARCHAR(255),
		modified_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		modified_by VARCHAR(255)
	);`

	queryBooks := `
	CREATE TABLE IF NOT EXISTS books (
		id SERIAL PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		description TEXT,
		image_url VARCHAR(255),
		release_year INT,
		price INT,
		total_page INT,
		thickness VARCHAR(50),
		category_id INT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		created_by VARCHAR(255),
		modified_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		modified_by VARCHAR(255)
	);`

	_, err := DB.Exec(queryCategories)
	if err != nil {
		log.Fatal("Gagal membuat tabel categories: ", err)
	}

	_, err = DB.Exec(queryBooks)
	if err != nil {
		log.Fatal("Gagal membuat tabel books: ", err)
	}
	fmt.Println("Tabel berhasil disiapkan!")
}