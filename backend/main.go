package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/wcomartin/ShopManager.go/auth"
	"github.com/wcomartin/ShopManager.go/seed" // New import
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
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

	fmt.Println("Server starting on port 8080...")
	http.ListenAndServe(":8080", mux)
}
