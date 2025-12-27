package main

import (
	"backend/configs"
	"backend/internal/auth"
	"fmt"
	"net/http"
)

func main() {
	conf := configs.LoadConfig()
	fmt.Printf("%+v\n", conf)
	router := http.NewServeMux()
	auth.NewAuthHandler(router, auth.AuthHandlerDeps{
		Config: conf,
	})
	//ебанный форк затер строку, какого хера
	// /auth/
	server := http.Server{
		Addr:    ":8081",
		Handler: router,
	}
	fmt.Println("Server is listening: 8081")
	server.ListenAndServe()
}
