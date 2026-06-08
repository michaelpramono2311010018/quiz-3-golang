package main

import (
	"quiz-3/controllers"
	"quiz-3/database"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Koneksi ke Database & Auto-migrate tabel
	database.ConnectDB()

	// 2. Inisialisasi Router Gin
	router := gin.Default()

	// 3. Implementasi Middleware Basic Auth
	// (Username: admin, Password: password)
	authorized := router.Group("/api", gin.BasicAuth(gin.Accounts{
		"admin": "password",
	}))

	// 4. Mendaftarkan Endpoints (Routes) untuk Books
	authorized.GET("/books", controllers.GetAllBooks)
	authorized.GET("/books/:id", controllers.GetBookByID)
	authorized.POST("/books", controllers.CreateBook)
	authorized.PUT("/books/:id", controllers.UpdateBook)
	authorized.DELETE("/books/:id", controllers.DeleteBook)

	// 5. Menjalankan Server di Port 8080
	router.Run(":8080")
}