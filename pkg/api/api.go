package api

import (
	"net/http"
	"test/pkg/handlers"
)

// инициализация хендлеров
func InitAPI() {
	http.HandleFunc("/order/", handlers.GetOrderByIDHandler)      //получение заказа по ID
	http.HandleFunc("/test-order", handlers.SendTestOrderHandler) //Добавление заказа по ID (отправка сообщения в Kafka)
}
