package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	dsn := "postgres://postgres:password@localhost:5432/app?sslmode=disable"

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

	name := "Катя"
	age := 22
	city := "Казань"

	_, err = db.Exec(" insert into users(name,age,city) values($1,$2,$3) ",
		name, age, city)
	if err != nil {
		log.Fatal("ERROR INSERT:", err)
	}
	fmt.Println("Добавили Катю")

	var foundName string
	var foundAge int
	var foundCity string

	err = db.QueryRow("SELECT name, age, city FROM users WHERE name = $1", "Катя").
		Scan(&foundName, &foundAge, &foundCity)
	if err != nil {
		log.Fatal("Ошибка QueryRow:", err)
	}
	fmt.Printf("Нашли: %s, %d лет, %s\n", foundName, foundAge, foundCity)

	rows, err := db.Query("SELECT id, name, age, city FROM users")
	if err != nil {
		log.Fatal("Ошибка Query:", err)
	}
	defer rows.Close()

	fmt.Println("\nВсе пользователи:")
	for rows.Next() {
		var id int
		var n string
		var a int
		var c string
		if err := rows.Scan(&id, &n, &a, &c); err != nil {
			log.Fatal("Ошибка Scan:", err)
		}
		fmt.Printf("ID %d | %s | %d | %s\n", id, n, a, c)
	}
}
