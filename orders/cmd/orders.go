package main

import (
	"Project_Calc/module_36/orders/pkg/api"
	"Project_Calc/module_36/orders/pkg/db"
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	// Инициализация БД в памяти.
	orderStart := db.Order{

		IsOpen:          true,
		DeliveryTime:    time.Now().Add(24 * time.Hour).Unix(),
		DeliveryAddress: "ул. Примерная, д. 123",
		Products: []db.Product{
			{
				Name:  "Колбаса",
				Price: 300,
			},
			{
				Name:  "Хлеб",
				Price: 25,
			},
		},
	}
	db := db.New()
	// Создание объекта API, использующего БД в памяти.
	api := api.New(db)

	// создаем ордер для старта
	firstOrd := db.NewOrder(orderStart)
	if firstOrd != 1 {
		fmt.Errorf("ордер не создан %d", firstOrd)
	}
	fmt.Printf("ордер с id %d создан", firstOrd)

	// Запуск сетевой службы и HTTP-сервера
	// на всех локальных IP-адресах на порту 80.
	err := http.ListenAndServe(":80", api.Router())
	if err != nil {
		log.Fatal(err)
	}
}
