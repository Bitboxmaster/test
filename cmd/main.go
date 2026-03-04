package main

import (
	"backend/configs"
	"backend/internal/auth"
	"backend/internal/link"
	"backend/pkg/db"
	"backend/pkg/middleware"
	"backend/pkg/request"
	"context"
	"fmt"
	"log"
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

	stack := middleware.Chain(
		middleware.Logging,
		middleware.CORS,
	)

	//ебанный форк затер строку, какого хера
	server := http.Server{
		Addr:    ":8081",
		Handler: stack(router),
	}
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt)
	log.Printf("Server is listening: 8081\n\n")
	go server.ListenAndServe()

	<-ch
	if err := server.Shutdown(context.Background()); err != nil {
		fmt.Println("Ошибка:", err)
	}
	request.Shutdown("Девочки, вы упали")
}
