package main

import (
	"log"
	"net/http"
	"test/pkg/api"
	"test/pkg/db"
	"test/pkg/kafka"
)

func main() {
	//Инициализация БД
	db.InitDB()

	//Запуск консьюмер в горутине
	go kafka.Consumer()

	//Восстановление кеша при запуске приложения
	if err := db.RestoreCache(); err != nil {
		log.Printf("Ошибка восстановления кеша: %v", err)
	}

	//Регистрация хендлеров
	http.Handle("/", http.FileServer(http.Dir("./web")))
	api.InitAPI()

	//Запуст HTTP сервера
	log.Println("Server started in port: 8081")
	err := http.ListenAndServe(":8081", nil)
	if err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
