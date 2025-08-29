package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"test/pkg/db"
	"test/pkg/kafka"
)

func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("(WriteJSON)Error encoding JSON: %v", err)
	}
}

// Хендлер для получения данных заказа по ID
func GetOrderByIDHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/order/"):]
	if id == "" {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "no id"})
		return
	}

	order, err := db.GetOrderByID(id)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "task not found"})
		return
	}

	WriteJSON(w, http.StatusOK, order)
}

// Хендлер для добавления заказа по ID в БД через кафку
func SendTestOrderHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		id = "test123"
	}
	kafka.Producer(id)
	w.Write([]byte("Тестовый заказ отправлен: " + id))
}
