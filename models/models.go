package models

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

func InitDB() (*sql.DB, error) {
	var err error

	intialConn := "postgres://postgres:0909@localhost/postgres?sslmode=disable"
	db, err := sql.Open("postgres", intialConn)
	if err != nil {
		return nil, err
	}

	dbname := "my_new_app_db"
	_ ,err = db.Exec(fmt.Sprintf("CREATE DATABASE %s", dbname))
	if err != nil {
		log.Println("Database might already exist, moving on...")
	}
	
	db.Close()

	newConn := fmt.Sprintf("postgres://postgres:0909@localhost/%s?sslmode=disable", dbname)
	db, err = sql.Open("postgres", newConn)
	if err != nil {
			log.Println(err)
			return nil, err
	}

	query := `CREATE TABLE IF NOT EXISTS WEB_URL (
        ID SERIAL PRIMARY KEY, 
        URL TEXT NOT NULL
    );`

	_, err = db.Exec(query)
    if err != nil {
        log.Println("Error creating table:", err)
        return nil, err
    }

    log.Println("Database and Table initialized successfully!")
    return db, nil
}
