package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

// Функция инициализации БД.
func InitDB() {
	//Строка подключения, берем данные из переменных окружения.
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"))

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}

	time.Sleep(2 * time.Second)

	//Проверка подключения к БД
	err = DB.Ping()
	if err != nil {
		log.Fatal("Ошибка проверки подключения:", err)
	}
	log.Println("Успешное подключение к БД.")

	//Создание таблиц
	_, err = DB.Exec(SCHEMA)
	if err != nil {
		log.Fatal("Ошибка создания таблицы:", err)
	}
	log.Println("Таблица инициализирована!")
}
