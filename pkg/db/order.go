package db

import (
	"log"
)

// Функция для сохранения заказа в БД
func SaveOrder(order *Order) error {
	tx, err := DB.Begin()
	if err != nil {
		log.Printf("Ошибка транзакции: %v", err)
		return err
	}
	defer tx.Rollback()

	// Сохранить основной заказ
	orderQuery := `INSERT INTO orders (order_uid, track_number, entry, locale, internal_signature, 
          customer_id, delivery_service, shardkey, sm_id, date_created, oof_shard) 
		  VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err = tx.Exec(orderQuery,
		order.OrderUID,
		order.TrackNumber,
		order.Entry,
		order.Locale,
		order.InternalSignature,
		order.CustomerID,
		order.DeliveryService,
		order.ShardKey,
		order.SmID,
		order.DateCreated,
		order.OofShard,
	)
	if err != nil {
		log.Printf("Ошибка запроса %s: %v", orderQuery, err)
		return err
	}

	// Сохранить доставку
	deliveryQuery := `INSERT INTO deliveries (order_uid, name, phone, zip, city, address, region, email) 
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err = tx.Exec(deliveryQuery,
		order.OrderUID,
		order.Delivery.Name,
		order.Delivery.Phone,
		order.Delivery.Zip,
		order.Delivery.City,
		order.Delivery.Address,
		order.Delivery.Region,
		order.Delivery.Email,
	)
	if err != nil {
		log.Printf("Ошибка запроса %s: %v", deliveryQuery, err)
		return err
	}

	// Сохранить платеж
	paymentQuery := `INSERT INTO payments (order_uid, transaction, request_id, currency, provider, amount, payment_dt, bank, delivery_cost, goods_total, custom_fee) 
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err = tx.Exec(paymentQuery,
		order.OrderUID,
		order.Payment.Transaction,
		order.Payment.RequestID,
		order.Payment.Currency,
		order.Payment.Provider,
		order.Payment.Amount,
		order.Payment.PaymentDT,
		order.Payment.Bank,
		order.Payment.DeliveryCost,
		order.Payment.GoodsTotal,
		order.Payment.CustomFee,
	)
	if err != nil {
		log.Printf("Ошибка запроса %s: %v", paymentQuery, err)
		return err
	}

	// Сохранить items
	for _, item := range order.Items {
		itemQuery := `INSERT INTO items (order_uid, chrt_id, track_number, price, rid, name, sale, size, total_price, nm_id, brand, status) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`
		_, err = tx.Exec(itemQuery,
			order.OrderUID,
			item.ChrtID,
			item.TrackNumber,
			item.Price,
			item.RID,
			item.Name,
			item.Sale,
			item.Size,
			item.TotalPrice,
			item.NmID,
			item.Brand,
			item.Status,
		)
		if err != nil {
			log.Printf("Ошибка запроса %s: %v", itemQuery, err)
			return err
		}
	}

	log.Printf("Добавлен заказ: %s", order.OrderUID)

	//Здесь происходит добавление заказа в кеш
	AddToCache(order)
	log.Printf("Добавлен заказ в кеш: %s", order.OrderUID)
	return tx.Commit()
}

// Функция получения заказа по ID
func GetOrderByID(orderUID string) (*Order, error) {
	//Проверяем наличие заказа к кеше, при наличии возвращаем его из кеша.
	if cacheOrder, exists := GetFromCache(orderUID); exists {
		return cacheOrder, nil
	}

	query := `
	SELECT 
		orders.*, 
		deliveries.*, 
		payments.*, 
		items.*
	FROM 
		orders
	JOIN 
		deliveries ON orders.order_uid = deliveries.order_uid
	JOIN 
		payments ON orders.order_uid = payments.order_uid
	JOIN 
		items ON orders.order_uid = items.order_uid
	WHERE 
		orders.order_uid = $1;
	`

	order := &Order{}
	var delivery Delivery
	var payment Payment
	var items []Item

	//Если заказ отсутствует в кеше, выполняем запрос в БД
	rows, err := DB.Query(query, orderUID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item Item
		err := rows.Scan(
			&order.OrderUID,
			&order.TrackNumber,
			&order.Entry,
			&delivery.Name,
			&delivery.Phone,
			&delivery.Zip,
			&delivery.City,
			&delivery.Address,
			&delivery.Region,
			&delivery.Email,
			&payment.Transaction,
			&payment.RequestID,
			&payment.Currency,
			&payment.Provider,
			&payment.Amount,
			&payment.PaymentDT,
			&payment.Bank,
			&payment.DeliveryCost,
			&payment.GoodsTotal,
			&payment.CustomFee,
			&item.ChrtID,
			&item.TrackNumber,
			&item.Price,
			&item.RID,
			&item.Name,
			&item.Sale,
			&item.Size,
			&item.TotalPrice,
			&item.NmID,
			&item.Brand,
			&item.Status,
			&order.Locale,
			&order.InternalSignature,
			&order.CustomerID,
			&order.DeliveryService,
			&order.ShardKey,
			&order.SmID,
			&order.DateCreated,
			&order.OofShard,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	order.Delivery = delivery
	order.Payment = payment
	order.Items = items

	//после получения заказа из БД добавляем его в кеш и возвращаем
	AddToCache(order)
	return order, nil
}
