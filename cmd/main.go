package main

import (
	"backend/configs"
	"backend/internal/auth"
	"backend/internal/link"
	"backend/internal/myuser"
	"backend/pkg/db"
	"backend/pkg/jwt"
	"backend/pkg/middleware"
	"backend/pkg/request"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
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
	myuserRepo := myuser.NewUserRepo(db)
	//Services
	authService := auth.NewAuthService(myuserRepo)
	jwtService := jwt.NewJWT(conf.Auth.Secret)
	//Handler
	auth.NewAuthHandler(router, auth.AuthHandlerDeps{
		Config:      conf,
		AuthService: authService,
	})

	link.NewLinkHandler(router, link.LinkHandlerDeps{
		LinkRepository: linkRepository,
		JWTService:     jwtService,
	})
	//middleware
	stack := middleware.Chain(
		middleware.Logging,
		middleware.CORS,
	)

	server := http.Server{
		Addr:    ":8081",
		Handler: stack(router),
	}
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt)
	log.Printf("Server is listening: 8081\n\n")
	go server.ListenAndServe()

	<-ch
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		fmt.Println("Ошибка при shutdown:", err)
	}
	request.Shutdown("Девочки, вы упали")
}
