package seed

import (
	"log"
	"os"
	"time" // Import time package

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
			Name:       "Admin User",
			FirstName:  "Admin",
			LastName:   "User",
			EmployeeID: "EMP001",
			Department: "IT",
			StartDate:  time.Now(),
			LastLogin:  time.Now(),
			LoginIP:    "127.0.0.1",
			CreatedBy:  0, // Assuming 0 for initial seed
			UpdatedBy:  0, // Assuming 0 for initial seed
			Email:      "admin@example.com",
			Password:   string(hashedPassword),
			Role:       "admin", // Assign admin role
		}
		db.FirstOrCreate(&adminUser, "email = ?", "admin@example.com")

		devAdminUser := auth.User{
			Name:       "Dev Admin User",
			FirstName:  "Dev",
			LastName:   "Admin",
			EmployeeID: "EMP002",
			Department: "Development",
			StartDate:  time.Now(),
			LastLogin:  time.Now(),
			LoginIP:    "127.0.0.1",
			CreatedBy:  0, // Assuming 0 for initial seed
			UpdatedBy:  0, // Assuming 0 for initial seed
			Email:      "dev_admin@example.com",
			Password:   string(hashedPassword),
			Role:       "admin", // Assign admin role
		}
		db.FirstOrCreate(&devAdminUser, "email = ?", "dev_admin@example.com")
	}
}
