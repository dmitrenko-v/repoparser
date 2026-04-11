package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"repoparser/data"
	"repoparser/services"
	"repoparser/transport"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dbpool, err := pgxpool.New(context.Background(), os.Getenv("DB_CONNSTRING"))
	if err != nil {
		log.Fatalln("Error connecting to db: ", err)
	}
	defer dbpool.Close()

	subscriptionRepo := data.NewSubscriptionRepo(dbpool)
	githubRepoRepo := data.NewGithubReporistory(dbpool)

	githubApiService := services.NewGithubApiService()
	subscriptionService := services.NewSubscriptionService(subscriptionRepo, githubRepoRepo, githubApiService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /subscribe", transport.MakeSubscriptionHttpHandler(subscriptionService))

	httpServer := &http.Server{
		Addr:              ":8080",
		ReadTimeout:       1 * time.Second,
		WriteTimeout:      1 * time.Second,
		IdleTimeout:       30 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
		Handler:           mux,
	}
	log.Fatal(httpServer.ListenAndServe())
}
