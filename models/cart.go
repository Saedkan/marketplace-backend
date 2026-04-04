package models

type Cart struct {
	ID uint `gorm:"primaryKey" json:"id"`
	UserID uint `gorm:"not null" json:"user_id"`
	ProductID uint `gorm:"not null" json:"product_id"`
	Quantity int `gorm:"not null;default:1" json:"quantity"`
	Product Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}