package main

import (
	"log"
	"os"
	"todo/pkg/db"
	"todo/pkg/server"
)

func main() {
	dbFile := "scheduler.db"
	if envDBFile := os.Getenv("TODO_DBFILE"); envDBFile != "" {
		dbFile = envDBFile
	}
	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("failed to close database: %v", err)
		}
	}()
	if err := server.Run("web"); err != nil {
		log.Panic(err)
	}
}
