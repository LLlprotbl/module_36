package api_test

import (
	"Project_Calc/module_36/orders/pkg/api"
	"Project_Calc/module_36/orders/pkg/db"
	"bytes"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestAPI_ordersHandler(t *testing.T) {
	// Создаём чистый объект API для теста.
	dbase := db.New()          // создаем новую "базу данных" (обычно in-memory для тестов)
	dbase.NewOrder(db.Order{}) //добавляем один пустой заказ в БД
	api := api.New(dbase)      // создаем API, передавая нашу тестовую БД
	// Создаём HTTP-запрос.
	req := httptest.NewRequest(http.MethodGet, "/orders", nil)
	// Создаём объект для записи ответа обработчика.
	rr := httptest.NewRecorder()
	// Вызываем маршрутизатор. Маршрутизатор для пути и метода запроса
	// вызовет обработчик. Обработчик запишет ответ в созданный объект.
	api.R.ServeHTTP(rr, req)
	// Проверяем код ответа.
	if !(rr.Code == http.StatusOK) {
		t.Errorf("код неверен: получили %d, а хотели %d", rr.Code, http.StatusOK)
	}
	// Читаем тело ответа.
	b, err := ioutil.ReadAll(rr.Body)
	if err != nil {
		t.Fatalf("не удалось раскодировать ответ сервера: %v", err)
	}
	// Раскодируем JSON в массив заказов.
	var data []db.Order
	err = json.Unmarshal(b, &data)
	if err != nil {
		t.Fatalf("не удалось раскодировать ответ сервера: %v", err)
	}
	// Проверяем, что в массиве ровно один элемент.
	const wantLen = 1
	if len(data) != wantLen {
		t.Fatalf("получено %d записей, ожидалось %d", len(data), wantLen)
	}
	// Также можно проверить совпадение заказов в результате
	// с добавленными в БД для теста.
}

// ----------------------------------------------------------------------------------
// тест создание нового заказа
func TestAPI_newOrdersHandler(t *testing.T) {
	// Создаём чистый объект API для теста.
	dbase := db.New()     // создаем новую "базу данных" (обычно in-memory для тестов)
	api := api.New(dbase) // создаем API, передавая нашу тестовую БД

	// создаем ордер
	newOrder := db.Order{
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
	// крнвертируем ордер в json
	jsonData, err := json.Marshal(newOrder)
	if err != nil {
		t.Errorf("не удалось преобразовать заказ в JSON: %v", err)
	}

	//  создаем httptest запрос
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewBuffer(jsonData))

	// Устанавливаем правильный Content-Type для JSON
	req.Header.Set("Content-Type", "application/json")

	// объектт для записи ответа
	rr := httptest.NewRecorder()

	// вызываем маршрутизатор
	api.R.ServeHTTP(rr, req)

	// Проверяем код ответа (должен быть 200 OK)
	if rr.Code != http.StatusOK {
		t.Errorf("код неверен: получили %d, а хотели %d", rr.Code, http.StatusOK)
	}

	// Читаем тело ответа
	body, err := ioutil.ReadAll(rr.Body)
	if err != nil {
		t.Fatalf("не удалось прочитать ответ сервера: %v", err)
	}
	// Преобразуем байты обратно в строку, а затем в число
	createdId, err := strconv.Atoi(string(body))
	if err != nil {
		t.Fatalf("не удалось преобразовать ID из ответа: %v", err)
	}

	// Проверяем, что ID валидный (больше 0)
	if createdId <= 0 {
		t.Errorf("получен невалидный ID: %d", createdId)
	}

}

// ---------------------------------------------------------------------------
// test updateOrderHandler обновляет данные заказа по ID.

func TestAPI_updateOrdersHandler(t *testing.T) {
	// создаем образец новой базы
	dbase := db.New()
	// создаем -api и передаем в нее нашу базу
	api := api.New(dbase)
	// добавляем орбер который бедем менять
	// добавляем заказ в БД который будем менять
	initialOrder := db.Order{
		IsOpen:          false, // начальное значение
		DeliveryAddress: "старый адрес",
		Products:        []db.Product{},
	}
	id := dbase.NewOrder(initialOrder)

	// создаем ордер который будем менять
	newOrderUp := db.Order{
		ID:              1,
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

	jsonDataUp, err := json.Marshal(newOrderUp)
	if err != nil {
		t.Errorf("не удалось преобразовать заказ в JSON: %v", err)
	}
	//создаем запрос
	req := httptest.NewRequest(http.MethodPatch, "/orders/"+strconv.Itoa(id), bytes.NewBuffer(jsonDataUp))

	// Устанавливаем правильный Content-Type для JSON
	req.Header.Set("Content-Type", "application/json")
	//  обьект для записи ответа
	rr := httptest.NewRecorder()
	// вызываем маршрутизатор
	api.R.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("код неверен: получили %d, а хотели %d", rr.Code, http.StatusOK)
	}

}

// ---------------------------------------------------------------------------
// test deleteOrderHandler удаляет заказ по ID.

func TestAPI_deleteOrderHandler(t *testing.T) {
	// создаем образец новой базы
	dbase := db.New()
	// создаем -api и передаем в нее нашу базу
	api := api.New(dbase)
	// добавляем орбер который бедем менять
	// добавляем заказ в БД который будем удолять
	initialOrder := db.Order{
		IsOpen:          false, // начальное значение
		DeliveryAddress: "старый адрес",
		Products:        []db.Product{},
	}
	id := dbase.NewOrder(initialOrder)

	//создаем запрос
	req := httptest.NewRequest(http.MethodDelete, "/orders/"+strconv.Itoa(id), nil)

	//  обьект для записи ответа
	rr := httptest.NewRecorder()
	// вызываем маршрутизатор
	api.R.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("код неверен: получили %d, а хотели %d", rr.Code, http.StatusOK)
	}

}
