package main

import (
	"backend/configs"
	"backend/internal/auth"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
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
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt)
	fmt.Println("Server is listening: 8081")
	go server.ListenAndServe()

	<-ch
	if err := server.Shutdown(context.Background()); err != nil {
		fmt.Println("Ошибка:", err)
	}
	fmt.Println("\nДевочки, вы упали")
}
