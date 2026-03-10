package main

import (
	"log"

	"github.com/PantherDave/eCommerceApiProject/db"
)

func main() {
	db, err := db.NewDatabase()
	if err != nil {
		log.Fatalf("error initializing database: %v", err)
	}
	defer db.Close()
	log.Println("Database connection established successfully")

	// do something with the database connection, e.g. run migrations, start API server, etc.
	// st := storer.NewMySQLStorer(db.GetDB())
}
