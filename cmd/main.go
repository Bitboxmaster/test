package main

import (
	"backend/configs"
	"backend/internal/hello"
	"fmt"
	"net/http"
)

func main() {
	conf := configs.LoadConfig()
	fmt.Printf("%+v\n", conf)
	router := http.NewServeMux()
	hello.NewHelloHandler(router)
	//ебанный форк затер строку, какого хера
	server := http.Server{
		Addr:    ":8081",
		Handler: router,
	}
	fmt.Println("Server is listening: 8081")
	server.ListenAndServe()
}
