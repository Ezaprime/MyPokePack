package database

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB() *sql.DB {
	db, err := sql.Open("sqlite3", "./mypokepack.db")
	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	CreateTables(db)

	return db
}

func CreateTables(db *sql.DB) {
	createTable := `
CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	username TEXT,
	email TEXT,
	password TEXT
);`

	_, err := db.Exec(createTable)
	if err != nil {
		panic(err)
	}

	createTable2 := `
CREATE TABLE IF NOT EXISTS cards (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER,
	pokemon_id INTEGER,
	pokemon_name TEXT,
	pokemon_types TEXT,
	pokemon_image TEXT
);`

	_, err = db.Exec(createTable2)
	if err != nil {
		panic(err)
	}

	log.Println("Tables créées")
}