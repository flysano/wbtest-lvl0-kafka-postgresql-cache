package kafka

import (
	"context"
	"encoding/json"
	"log"
	"test/pkg/db"
	"time"

	"github.com/segmentio/kafka-go"
)

// Продюсер кафка для отправки сообщений. Отправка происходит через веб-интерфейс
func Producer(uid string) {
	//подключение к кафка брокеру
	w := kafka.NewWriter(kafka.WriterConfig{
		Brokers:  []string{"kafka:9091"},
		Topic:    "orders",
		Balancer: &kafka.LeastBytes{},
	})

	// Тестовый заказ
	order := db.Order{
		OrderUID:          uid,
		TrackNumber:       "TRACKTEST123",
		Entry:             "WBIL",
		Locale:            "en",
		InternalSignature: "test",
		CustomerID:        "test",
		DeliveryService:   "test",
		ShardKey:          "test",
		SmID:              999,
		DateCreated:       time.Now(),
		OofShard:          "test",

		Delivery: db.Delivery{
			Name:    "Test Testov",
			Phone:   "+9720000000",
			Zip:     "2639809",
			City:    "Kiryat Mozkin",
			Address: "Ploshad Mira 15",
			Region:  "Kraiot",
			Email:   "test@gmail.com",
		},

		Payment: db.Payment{
			Transaction:  "b563feb7b2b84b6test",
			RequestID:    "",
			Currency:     "USD",
			Provider:     "wbpay",
			Amount:       1817,
			PaymentDT:    1637907727,
			Bank:         "alpha",
			DeliveryCost: 1500,
			GoodsTotal:   317,
			CustomFee:    0,
		},

		Items: []db.Item{
			{
				ChrtID:      9934930,
				TrackNumber: "WBILMTESTTRACK",
				Price:       453,
				RID:         "ab4219087a764ae0btest",
				Name:        "Mascaras",
				Sale:        30,
				Size:        "0",
				TotalPrice:  317,
				NmID:        2389212,
				Brand:       "Vivienne Sabo",
				Status:      202,
			},
		},
	}

	//конвертируем заказ в JSON
	value, err := json.Marshal(order)
	if err != nil {
		log.Printf("Ошибка парсинга JSON: %v", err)
	}

	//отправляем JSON в топик
	err = w.WriteMessages(context.Background(),
		kafka.Message{
			Key:   []byte(uid),
			Value: value,
		},
	)
	if err != nil {
		log.Printf("Ошибка отправки: %v", err)
	}
	w.Close()
}
