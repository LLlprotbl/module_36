package db_test

import (
	"Project_Calc/module_36/orders/pkg/db"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	//тест конструктора
	kon := db.New()
	if kon == nil {
		t.Fatal("New() returned nil")
	}
	if kon.ID != 1 {
		t.Errorf("Expected ID 1, got %d", kon.ID)
	}

	// тест NewOrder
	order1 := db.Order{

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

	order2 := db.Order{
		IsOpen:          false,
		DeliveryTime:    time.Now().Add(24 * time.Hour).Unix(),
		DeliveryAddress: "ул. Примерная, д. 12345",
		Products: []db.Product{
			{
				Name:  "Сыр",
				Price: 350,
			},
			{
				Name:  "Помидоры",
				Price: 10,
			},
		},
	}
	// Тестируем создение ордера
	ordersID := kon.NewOrder(order1)

	if ordersID != 1 {
		t.Errorf("неверный ID ордера дожен быть: 1 а получили %d", ordersID)
	}
	if len(kon.Store) != 1 {
		t.Errorf("Ожидаемый заказ 1, а получли %d", len(kon.Store))
	}

	// добавляем 2й ордер
	kon.NewOrder(order2)

	// тест на Orders возвращает все заказы.
	ordersInp := kon.Orders()
	if len(ordersInp) != 2 {
		t.Errorf("Должно вернуться 2 ордера. а вернулось:%d", len(ordersInp))
	}

	// тест // UpdateOrder обновляет данные заказа по ID.

	orderUpd := db.Order{
		ID:              1,
		IsOpen:          true,
		DeliveryTime:    time.Now().Add(10 * time.Hour).Unix(),
		DeliveryAddress: "ул. Пушкина, д. 12",
		Products: []db.Product{
			{
				Name:  "Кетчуп",
				Price: 50,
			},
			{
				Name:  "Огурцы",
				Price: 100,
			},
		},
	}
	// обновляем ордер 1
	kon.UpdateOrder(orderUpd)
	newOrd, ok := kon.Store[ordersID]
	if !ok {
		t.Fatal("Order not found after update")
	}
	if len(newOrd.DeliveryAddress) == 0 {
		t.Errorf("поле с адрессом пустое: %d, должно содержать адресс", len(newOrd.DeliveryAddress))
	}

	if len(newOrd.Products) == 0 {
		t.Errorf("продукты не добавились: %d, ", len(newOrd.Products))
	}

	// тест DeleteOrder удаляет заказ по ID.

	// ордер оторый будем удолять бедет id 3

	orderDel := db.Order{
		IsOpen:          true,
		DeliveryTime:    time.Now().Add(10 * time.Hour).Unix(),
		DeliveryAddress: "ул. Пушкина, д. 12",
		Products: []db.Product{
			{
				Name:  "Кетчуп",
				Price: 50,
			},
			{
				Name:  "Огурцы",
				Price: 100,
			},
		},
	}
	ordDel := kon.NewOrder(orderDel)
	// проверям- существует ли ордер
	if _, exists := kon.Store[ordDel]; !exists {
		t.Fatal("Ордер не создан")
	}
	// удоляем ордер с id 5
	kon.DeleteOrder(3)

	if _, exists := kon.Store[ordDel]; exists {
		t.Error("Ордер не удален")
	}

}
