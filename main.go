package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"marketplace-backend/config"
	"marketplace-backend/handlers"
	"marketplace-backend/middleware"
	"marketplace-backend/models"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using defaults")
	}

	config.ConnectDatabase()

	err := config.DB.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Product{},
		&models.Cart{},
		&models.Order{},
		&models.OrderItem{},
	)
	if err != nil {
		log.Fatal("Migration failed:", err)
	}
	fmt.Println("Database migrated!")

	seedData()
    
    r := gin.Default()
	
	auth := r.Group("/auth")
    {
        auth.POST("/register", handlers.Register)
        auth.POST("/login", handlers.Login)
    }

	r.GET("/products", handlers.GetProducts)
	r.GET("/products/:id", handlers.GetProductsByID)
	r.GET("/categories", handlers.GetCategories)

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/profile", handlers.GetProfile)
		protected.PUT("/profile/password", handlers.ChangePassword)

		protected.GET("/users", middleware.AdminMiddleware(), handlers.GetUsers)


        protected.GET("/cart", handlers.GetMyCart)
        protected.POST("/cart", handlers.AddToCart)
        protected.DELETE("/cart/:id", handlers.RemoveFromCart)


        protected.POST("/products", middleware.AdminMiddleware(), handlers.CreateProduct)
        protected.PUT("/products/:id", middleware.AdminMiddleware(), handlers.UpdateProduct)
        protected.DELETE("/products/:id", middleware.AdminMiddleware(), handlers.DeleteProduct)

		protected.POST("/categories", middleware.AdminMiddleware(), handlers.CreateCategory)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server running on http://localhost:%s\n", port)
	r.Run(":" + port)
}

func seedData() {
	var count int64
	config.DB.Model(&models.Category{}).Count(&count)
	if count > 0 {
		return
	}

	categories := []models.Category{
        {Name: "Электроника"},
        {Name: "Одежда"},
        {Name: "Книги"},
        {Name: "Дом и сад"},
    }
	config.DB.Create(&categories)

    products := []models.Product{
        {Name: "iPhone 15", Description: "Новый iPhone", Price: 999.99, Stock: 10, CategoryID: 1},
        {Name: "Samsung TV", Description: "4K телевизор", Price: 599.99, Stock: 5, CategoryID: 1},
        {Name: "Футболка", Description: "Хлопковая футболка", Price: 29.99, Stock: 100, CategoryID: 2},
        {Name: "Go-программирование", Description: "Книга по Go", Price: 49.99, Stock: 20, CategoryID: 3},
    }
    config.DB.Create(&products)

    fmt.Println("Test data seeded!")
}