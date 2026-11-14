package main

import (
	"auth-service/internal/email"
	"auth-service/internal/handler"
	"auth-service/internal/messaging"
	"auth-service/internal/middleware"
	"auth-service/internal/repository"
	"auth-service/internal/service"
	"encoding/json"
	"log"
	"net/http"
	"os"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	db, err := repository.NewPostgresPool(databaseURL)

	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// NATS connection
	natsURL := os.Getenv("NATS_URL")

	if natsURL == "" {
		natsURL = "nats://nats:4222"
	}

	natsClient, err := messaging.NewNATSConnection(natsURL)

	if err != nil {
		log.Fatal("NATS connection faild: ", err)
	}

	defer natsClient.Close()

	// NATS publisher
	publisher := messaging.NewPublisher(natsClient.Conn())

	userRepo := repository.NewUserRepository(db)
	passwordRepo := repository.NewPasswordRepository(db)

	// SMTP server
	emailSender := email.NewSMTPSender(
		"localhost", 
		"6543", 
		"soumya", 
		"soumya@123", 
		"soumyadipdey802@gmail.com",
	)

	authService := service.NewAuthService(
		userRepo, 
		passwordRepo, 
		emailSender, 
		"http://localhost:8080/", 
		publisher,
	)

	authHandler := handler.NewAuthHandler(authService)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]string{
			"message": "Welcome to Go API Version 2!",
			"service": "go-api",
			"version": "v2",
			"status":  "updated",
		})
	})

	http.HandleFunc("/signup", authHandler.Signup)
	http.HandleFunc("/signin", authHandler.Signin)

	meHandler := http.HandlerFunc(handler.GetMe)

	http.Handle(
		"/users/me",
		middleware.Auth(meHandler),
	)

	log.Println("Auth service is running on: 8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
