package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"repoparser/data"
	"repoparser/services"
	"repoparser/transport"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	notificationSenderEmailEnvVariable = "NOTIFICATION_SENDER_EMAIL"
	smtpHostEnvVariable                = "SMTP_HOST"
	smtpPasswordEnvVariable            = "SMTP_PASSWORD"
	smtpPortEnvVariable                = "SMTP_PORT"
)

var notificationSenderEmail = os.Getenv(notificationSenderEmailEnvVariable)
var smtpHost = os.Getenv(smtpHostEnvVariable)
var smtpPassword = os.Getenv(smtpPasswordEnvVariable)
var smtpPort = os.Getenv(smtpPortEnvVariable)

func main() {
	checkEnvVariables()
	dbpool, err := pgxpool.New(context.Background(), os.Getenv("DB_CONNSTRING"))
	if err != nil {
		log.Fatalln("Error connecting to db: ", err)
	}
	defer dbpool.Close()

	subscriptionRepo := data.NewSubscriptionRepo(dbpool)
	githubRepoRepo := data.NewGithubReporistory(dbpool)

	emailNotitifer := services.NewEmailNotifier(notificationSenderEmail, smtpPassword, smtpHost, smtpPort)

	githubApiService := services.NewGithubApiService()
	subscriptionService := services.NewSubscriptionService(subscriptionRepo, githubRepoRepo, githubApiService, emailNotitifer)
	updateCheckingService := services.NewRepoUpdateCheckingService(subscriptionRepo, emailNotitifer, githubApiService)

	updateCheckTicker := time.NewTicker(10 * time.Second)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				err, ok := r.(error)
				if !ok {
					err = fmt.Errorf("panic: %v", r)
				}

				log.Printf("panic occured in update sending worker: %v", err)
			}
		}()

		for range updateCheckTicker.C {
			err := updateCheckingService.SendUpdates(context.Background())
			if err != nil {
				log.Printf("error occured in update sending worker: %v", err)
			}
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /subscribe", transport.MakeSubscriptionRestHandler(subscriptionService))
	mux.HandleFunc("GET /confirm/", transport.MakeConfirmSubscriptionRestHandler(subscriptionService))
	mux.HandleFunc("GET /unsubscribe/", transport.MakeUnsubscribeRestHandler(subscriptionService))
	mux.HandleFunc("GET /subscriptions", transport.MakeGetSubscriptionsHandler(subscriptionService))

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

func checkEnvVariables() {
	if len(smtpPassword) == 0 {
		log.Fatalln(smtpPasswordEnvVariable + " env variable is required")
	}
	if len(smtpHost) == 0 {
		log.Fatalln(smtpHostEnvVariable + " env variable is required")
	}
	if len(notificationSenderEmail) == 0 {
		log.Fatalln(notificationSenderEmailEnvVariable + " env variable is required")
	}
	if len(smtpPort) == 0 {
		log.Fatalln(smtpPort + " env variable is required")
	}
}
