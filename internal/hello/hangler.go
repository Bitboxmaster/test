package hello

import (
	"fmt"
	"net/http"
)

// func hello(w http.ResponseWriter, req *http.Request) {
// 	fmt.Println("Hello")
// }

type HelloHandler struct{}

func NewHelloHandler(router *http.ServeMux) {
	handler := &HelloHandler{}
	router.HandleFunc("/hello", handler.Hello())
}
func (handler *HelloHandler) Hello() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		// 1. Выводим лог в консоль
		fmt.Println("Получен запрос на /hello")

		// 2. Устанавливаем заголовок, чтобы сказать браузеру, что это текст
		w.Header().Set("Content-Type", "text/plain")

		// 3. Пишем ответ клиенту (в браузер)
		fmt.Fprintln(w, "Hello from Go Server!")
	}
}
