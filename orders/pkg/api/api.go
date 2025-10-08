package api

import (
	"Project_Calc/module_36/orders/pkg/db"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// API приложения.
type API struct {
	R  *mux.Router // маршрутизатор запросов
	db *db.DB      // база данных
}

// Конструктор API.
func New(db *db.DB) *API {
	api := API{}
	api.db = db
	api.R = mux.NewRouter()
	api.endpoints()
	api.R.Use(api.HeadersMiddleware)
	return &api
}

// HeadersMiddleware устанавливает заголовки ответа сервера.
func (api *API) HeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}

// Router возвращает маршрутизатор запросов.
func (api *API) Router() *mux.Router {
	return api.R
}

// Регистрация методов API в маршрутизаторе запросов.
func (api *API) endpoints() {
	api.R.HandleFunc("/orders", api.ordersHandler).Methods(http.MethodGet)
	api.R.HandleFunc("/orders", api.newOrderHandler).Methods(http.MethodPost)
	api.R.HandleFunc("/orders/{id}", api.updateOrderHandler).Methods(http.MethodPatch)
	api.R.HandleFunc("/orders/{id}", api.deleteOrderHandler).Methods(http.MethodDelete)

}

// ordersHandler возвращает все заказы.
func (api *API) ordersHandler(w http.ResponseWriter, r *http.Request) {
	// Получение данных из БД.
	orders := api.db.Orders()
	// Отправка данных клиенту в формате JSON.
	json.NewEncoder(w).Encode(orders)
}

// newOrderHandler создает новый заказ.
func (api *API) newOrderHandler(w http.ResponseWriter, r *http.Request) {
	var o db.Order
	err := json.NewDecoder(r.Body).Decode(&o)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	id := api.db.NewOrder(o)
	w.Write([]byte(strconv.Itoa(id)))
}

// updateOrderHandler обновляет данные заказа по ID.
func (api *API) updateOrderHandler(w http.ResponseWriter, r *http.Request) {
	// Считывание параметра {id} из пути запроса.
	// Например, /orders/45.
	s := mux.Vars(r)["id"]
	id, err := strconv.Atoi(s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// Декодирование в переменную тела запроса,
	// которое должно содержать JSON-представление
	// обновляемого объекта.
	var o db.Order
	err = json.NewDecoder(r.Body).Decode(&o)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	o.ID = id
	// Обновление данных в БД.
	api.db.UpdateOrder(o)
	// Отправка клиенту статуса успешного выполнения запроса
	w.WriteHeader(http.StatusOK)
}

// deleteOrderHandler удаляет заказ по ID.
func (api *API) deleteOrderHandler(w http.ResponseWriter, r *http.Request) {
	s := mux.Vars(r)["id"]
	id, err := strconv.Atoi(s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	api.db.DeleteOrder(id)
	w.WriteHeader(http.StatusOK)
}
