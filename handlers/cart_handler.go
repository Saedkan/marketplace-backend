package handlers

import (
	"net/http"
	"strconv"
	"marketplace-backend/config"
	"marketplace-backend/models"
	"marketplace-backend/middleware"

	"github.com/gin-gonic/gin"
)

func GetMyCart(c *gin.Context) {
    userID := middleware.GetUserID(c)
    
    var cartItems []models.Cart
    config.DB.Preload("Product").Where("user_id = ?", userID).Find(&cartItems)
    
    c.JSON(http.StatusOK, cartItems)
}

func AddToCart(c *gin.Context) {
    userID := middleware.GetUserID(c)
    
    var req struct {
        ProductID uint `json:"product_id" binding:"required"`
        Quantity  int  `json:"quantity" binding:"required,min=1"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    var product models.Product
    if err := config.DB.First(&product, req.ProductID).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
        return
    }

    var existingCart models.Cart
    result := config.DB.Where("user_id = ? AND product_id = ?", userID, req.ProductID).First(&existingCart)
    
    if result.Error == nil {
        existingCart.Quantity += req.Quantity
        config.DB.Save(&existingCart)
        c.JSON(http.StatusOK, existingCart)
    } else {
        cartItem := models.Cart{
            UserID:    userID,
            ProductID: req.ProductID,
            Quantity:  req.Quantity,
        }
        config.DB.Create(&cartItem)
        c.JSON(http.StatusCreated, cartItem)
    }
}

func RemoveFromCart(c *gin.Context) {
    userID := middleware.GetUserID(c)
    id, _ := strconv.Atoi(c.Param("id"))
    
    result := config.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Cart{})
    if result.RowsAffected == 0 {
        c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Item removed from cart"})
}