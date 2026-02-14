package main

import (
	"backend/configs"
	"backend/internal/auth"
	"backend/internal/link"
	"backend/pkg/db"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
)

func main() {
	conf := configs.LoadConfig()
	db := db.NewDb(conf)
	fmt.Printf("%+v\n", *conf)
	router := http.NewServeMux()
	// repo
	linkRepository := link.NewLinkRepository(link.LinkRepositoryDeps{
		Database: db,
	})
	auth.NewAuthHandler(router, auth.AuthHandlerDeps{
		Config: conf,
	})

	link.NewLinkHandler(router, link.LinkHandlerDeps{
		LinkRepository: linkRepository,
	})

	//ебанный форк затер строку, какого хера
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
