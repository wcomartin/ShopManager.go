package seed

import (
	"log"
	"os"

	"github.com/wcomartin/ShopManager.go/auth"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Seed seeds the database with initial data for development environments.
func Seed(db *gorm.DB) {
	if os.Getenv("APP_ENV") == "development" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte("test1234"), bcrypt.DefaultCost)
		if err != nil {
			log.Fatal(err)
		}

		adminUser := auth.User{
			Name:     "Admin User",
			Email:    "admin@example.com",
			Password: string(hashedPassword),
		}
		db.FirstOrCreate(&adminUser, "email = ?", "admin@example.com")

		devAdminUser := auth.User{
			Name:     "Dev Admin User",
			Email:    "dev_admin@example.com",
			Password: string(hashedPassword),
		}
		db.FirstOrCreate(&devAdminUser, "email = ?", "dev_admin@example.com")
	}
}
