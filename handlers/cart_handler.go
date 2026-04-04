package handlers

import (
	"net/http"
	"strconv"
	"marketplace-backend/config"
	"marketplace-backend/models"

	"github.com/gin-gonic/gin"
)

func GetCart(c *gin.Context) {
	userID, _ := strconv.Atoi(c.Param("user_id"))

	var cartItems []models.Cart
	config.DB.Preload("Product").Where("user_id = ?", userID).Find(&cartItems)

	c.JSON(http.StatusOK, cartItems)
}

func AddToCart(c *gin.Context) {
	var cartItem models.Cart

	if err := c.ShouldBindJSON(&cartItem); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Create(&cartItem)
	c.JSON(http.StatusCreated, cartItem)
}

func RemoveFromCart(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	result := config.DB.Delete(&models.Cart{}, id)
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Item removed from cart"})
}