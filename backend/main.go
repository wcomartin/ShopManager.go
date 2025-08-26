package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/rs/cors" // New import

	"github.com/wcomartin/ShopManager.go/auth"
	"github.com/wcomartin/ShopManager.go/inventory" // New import
	"github.com/wcomartin/ShopManager.go/seed"
	"gorm.io/gorm"
	sqlite "github.com/glebarez/sqlite" // New import for pure Go SQLite driver
)

func main() {
	db, err := gorm.Open(sqlite.Open("/app/data/shop.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// Migrate the schema
	db.AutoMigrate(&auth.User{}, &inventory.Product{}, &inventory.SKU{}, &inventory.InventoryTransaction{})

	// Seed data
	seed.Seed(db) // Call the seed function

	mux := http.NewServeMux()

	mux.HandleFunc("/api/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"message": "Hello from the Go API!"})
	})

	auth.RegisterRoutes(mux, db)

	fs := http.FileServer(http.Dir("../frontend/dist"))
	mux.Handle("/", fs)

	// Explicitly configure CORS
	corsOptions := cors.Options{
		AllowedOrigins: []string{"*"}, // Allow all origins for development
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		ExposedHeaders: []string{"Link"},
		AllowCredentials: true,
		MaxAge: 300, // Maximum age of preflight response
	}
	corsHandler := cors.New(corsOptions).Handler(mux) // Wrap the mux with CORS middleware

	fmt.Println("Server starting on port 8080...")
	http.ListenAndServe(":8080", corsHandler) // Use the CORS wrapped handler
}
