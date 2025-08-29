package db

import (
	"log"
	"sync"
)

var (
	orderCache = make(map[string]*Order) //кеш в виде мапы
	cacheMutex = &sync.RWMutex{}
)

// Функция добавления данных к кеш
func AddToCache(order *Order) {
	//Мьютим доступ к кешу
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	//добовляем данные в кеш
	orderCache[order.OrderUID] = order
}

// Функция полученя данных из кеша
func GetFromCache(orderUID string) (*Order, bool) {
	//Мьютим доступ к кешу на запить (можно только читать)
	cacheMutex.RLock()
	defer cacheMutex.RUnlock()

	//извлекаем данные из кеша и возвращаем их
	order, exists := orderCache[orderUID]
	return order, exists
}

// Функция восттановления данных из кеша при запуске
func RestoreCache() error {
	//Делаем запрос в БД на восстановление 100 заказов
	rows, err := DB.Query(`
		SELECT order_uid FROM orders
		ORDER BY date_created DESC
		LIMIT 100
	`)

	if rows == nil {
		return nil
	}

	if err != nil {
		log.Println("Ошибка запроса в БД")
		return err
	}

	defer rows.Close()

	for rows.Next() {
		var orderUID string
		err := rows.Scan(&orderUID)
		if err != nil {
			return err
		}
		//здесь добавляем 100 заказов в кеш
		order, err := GetOrderByID(orderUID)
		if err == nil {
			AddToCache(order)
		}
	}
	log.Printf("Восстановлено %d заказов в кеш", len(orderCache))
	return nil
}
