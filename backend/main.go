package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/rs/cors" // New import

	"github.com/wcomartin/ShopManager.go/auth"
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
	db.AutoMigrate(&auth.User{})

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

	// Apply CORS middleware to the mux
	corsHandler := cors.Default().Handler(mux)

	fmt.Println("Server starting on port 8080...")
	http.ListenAndServe(":8080", corsHandler) // Use the CORS wrapped handler
}
