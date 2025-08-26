package inventory

import (
	"time"

	"gorm.io/gorm"
)

// Product represents a general product in the inventory.
type Product struct {
	gorm.Model
	Name        string `json:"name" gorm:"unique;not null"`
	Description string `json:"description"`
}

// SKU represents a specific Stock Keeping Unit for a product.
type SKU struct {
	gorm.Model
	ProductID   uint      `json:"product_id" gorm:"not null"`
	Product     Product   `json:"-"` // Belongs to Product
	Name        string    `json:"name" gorm:"unique;not null"`
	Type        string    `json:"type" gorm:"not null"` // e.g., "disposable", "equipment"
	CurrentStock int      `json:"current_stock" gorm:"default:0"`
}

// InventoryTransaction represents a record of inventory movement.
type InventoryTransaction struct {
	gorm.Model
	SKUID     uint      `json:"sku_id" gorm:"not null"`
	SKU       SKU       `json:"-"` // Belongs to SKU
	UserID    uint      `json:"user_id" gorm:"not null"` // User who performed the transaction
	Type      string    `json:"type" gorm:"not null"` // e.g., "input", "take_out", "return"
	Quantity  int       `json:"quantity" gorm:"not null"`
	Timestamp time.Time `json:"timestamp"`
}
