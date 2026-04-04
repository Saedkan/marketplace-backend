package models

import "time"

type Order struct {
	ID uint `gorm:"primaryKey" json:"id"`
	UserID uint `gorm:"not null" json:"user_id"`
	TotalPrice float64 `gorm:"not null" json:"total_price"`
	Status string `gorm:"default:pending" json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type OrderItem struct {
	ID uint `gorm:"primaryKey" json:"id"`
	OrderID uint `gorm:"not null" json:"order_id"`
	ProductID uint `gorm:"not null" json:"product_id"`
	Quantity int `gorm:"not null" json:"quantity"`
	Price float64 `gorm:"not null" json:"price"`
	Product Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}