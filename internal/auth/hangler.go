package auth

import (
	"backend/configs"
	"backend/pkg/resp"
	"encoding/json"
	"fmt"
	"net/http"
)

// func hello(w http.ResponseWriter, req *http.Request) {
// 	fmt.Println("Hello")
// }

type AuthHandlerDeps struct {
	*configs.Config
}
type AuthHandler struct {
	*configs.Config
}

func NewAuthHandler(router *http.ServeMux, deps AuthHandlerDeps) {
	handler := &AuthHandler{
		Config: deps.Config,
	}
	router.HandleFunc("POST /auth/login", handler.Login())
	router.HandleFunc("POST /auth/register", handler.Register())

}
func (handler *AuthHandler) Login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//Боди чтение
		var payload LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
    		resp.Json(w, "invalid request", http.StatusBadRequest)
     		return
		}
		fmt.Println(payload)

		//вывод секрета
		fmt.Println(handler.Config.Auth.Secret + " секрет")
		// Выводим лог в консоль
		fmt.Println("Получен запрос на /auth/login")

		// Пишем ответ клиенту
		data := LoginPesponse{
			Token:   "123",
			Message: "Hello from Login",
		}
		resp.Json(w, data, http.StatusCreated)

	}
}

func (handler *AuthHandler) Register() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. Выводим лог в консоль
		fmt.Println("Получен запрос на /auth/register")

		// 2. Устанавливаем заголовок, чтобы сказать браузеру, что это текст
		w.Header().Set("Content-Type", "text/plain")

		// 3. Пишем ответ клиенту (в браузер)
		fmt.Fprintln(w, "Hello from Register!")
	}
}
