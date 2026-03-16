package main

import (
	"log"

	"github.com/PantherDave/eCommerceApiProject/db"
	"github.com/PantherDave/eCommerceApiProject/ecomm-api/handler"
	"github.com/PantherDave/eCommerceApiProject/ecomm-api/server"
	"github.com/PantherDave/eCommerceApiProject/ecomm-api/storer"
)

func main() {
	db, err := db.NewDatabase()
	if err != nil {
		log.Fatalf("error initializing database: %v", err)
	}
	defer db.Close()
	log.Println("Database connection established successfully")

	// do something with the database connection, e.g. run migrations, start API server, etc.
	st := storer.NewMySQLStorer(db.GetDB())
	srv := server.NewServer(st)
	hdlr := handler.NewHandler(srv)
	handler.RegisterRoutes(hdlr)
	handler.Start(":8080")
}
