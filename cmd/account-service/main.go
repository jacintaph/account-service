package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"github.com/joho/godotenv"
	"github.com/jacintaph/account-service/internal/account/adapters/repository"


	sqlserverdriver "gorm.io/driver/sqlserver"

)



func main() {
	err := godotenv.Load() // Load environment variables from .env file
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	dbHost := os.Getenv("DB_HOST")
	dbName := os.Getenv("DB_NAME")
	dbUser := os.Getenv("DB_USER")
	dbPort := os.Getenv("DB_PORT")
	dbPassword := os.Getenv("DB_PASSWORD")

	dsn := fmt.Sprintf("sqlserver://%s:%s@%s:%s?database=%s",
		dbUser, dbPassword, dbHost, dbPort, dbName)


	db, err2 := gorm.Open(sqlserverdriver.Open(dsn), &gorm.Config{})
	if err2 != nil {
		log.Fatalf("Error connecting to the database: %v", err)
	}

	userRepo := repository.NewUserRepository(db)

	err2 := repo.db.WithContext(ctx).Find(fromDomainUser(user)).Error

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "Account service is healthy")
	})

	// Start the HTTP server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // set default port
	}
	
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Failed to start account service: %v", err)
	}

}