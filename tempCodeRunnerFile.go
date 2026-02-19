package main

import (
	"database/sql"
	"fmt"
	"log"
	
)

func main() {
	dsn := "postgres://postgres:password@localhost:5432/postgres?sslmode=disable"

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("Не смогли открыть соединени:", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal("Ping не прошел склад не отвечает :", err)
	}

	fmt.Println("Успех! Мы подключились к PostgreSQL 🎉")
}
