package auth

import (
	"backend/configs"
	"backend/pkg/request"
	"backend/pkg/resp"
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
		//Боди чтениe
		body, err := request.HandleBody[LoginRequest](&w, r)
		if err != nil {
			return
		}
		fmt.Printf("%+v\n", *body)

		//вывод секрета
		fmt.Println(handler.Config.Auth.Secret + " секрет")
		// Выводим лог в консоль
		fmt.Println("Получен запрос на /auth/login")

		// Пишем ответ клиенту
		data := LoginResponse{
			Token:   handler.Config.Auth.Secret, // token
			Message: "Hello from Login",
		}

		resp.Json(w, data, http.StatusCreated)

	}
}

func (handler *AuthHandler) Register() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//Боди чтениe
		body, err := request.HandleBody[RegisterRequest](&w, r)
		if err != nil {
			return
		}
		fmt.Printf("%+v\n", *body)

		//вывод секрета
		fmt.Println(handler.Config.Auth.Secret + " секрет")
		// Выводим лог в консоль
		fmt.Println("Получен запрос на /auth/register")

		// Пишем ответ клиенту
		data := LoginResponse{
			Token:   handler.Config.Auth.Secret, // token
			Message: "Hello from Login",
		}
		resp.Json(w, data, http.StatusCreated)
	}
}
