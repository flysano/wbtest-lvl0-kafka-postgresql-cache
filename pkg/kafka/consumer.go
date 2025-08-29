package kafka

import (
	"context"
	"encoding/json"
	"log"
	"test/pkg/db"

	"github.com/segmentio/kafka-go"
)

// Консьюмер кафка. Читает сообщения в топике, добавляет данные в БД
func Consumer() {
	//подключение к кафка брокеру
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"kafka:9091"},
		Topic:   "orders",
	})
	log.Printf("Успешное подключение к Kafka")
	defer r.Close()

	//цикл для чтения сообщений кафка
	for {
		m, err := r.ReadMessage(context.Background())
		if err != nil {
			log.Printf("Ошибка чтения сообщения: %v", err)
			continue
		}

		var order db.Order
		err = json.Unmarshal(m.Value, &order)
		if err != nil {
			log.Printf("Ошибка парсинга JSON: %v", err)
			continue
		}

		err = db.SaveOrder(&order)
		if err != nil {
			log.Printf("Ошибка сохранения заказа: %v", err)
			continue
		}
	}
}
