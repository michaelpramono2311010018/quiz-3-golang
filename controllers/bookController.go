package controllers

import (
	"database/sql"
	"net/http"
	"quiz-3/database"
	"quiz-3/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GET /api/books (Menampilkan semua buku)
func GetAllBooks(c *gin.Context) {
	rows, err := database.DB.Query("SELECT id, title, description, image_url, release_year, price, total_page, thickness, category_id FROM books")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var b models.Book
		err := rows.Scan(&b.ID, &b.Title, &b.Description, &b.ImageURL, &b.ReleaseYear, &b.Price, &b.TotalPage, &b.Thickness, &b.CategoryID)
		if err != nil {
			continue
		}
		books = append(books, b)
	}

	c.JSON(http.StatusOK, gin.H{"data": books})
}

// GET /api/books/:id (Detail buku)
func GetBookByID(c *gin.Context) {
	id := c.Param("id")
	var b models.Book

	err := database.DB.QueryRow("SELECT id, title, description, image_url, release_year, price, total_page, thickness, category_id FROM books WHERE id = $1", id).
		Scan(&b.ID, &b.Title, &b.Description, &b.ImageURL, &b.ReleaseYear, &b.Price, &b.TotalPage, &b.Thickness, &b.CategoryID)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Buku tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": b})
}

// POST /api/books (Tambah buku)
func CreateBook(c *gin.Context) {
	var b models.Book
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validasi Tahun Rilis (1980 - 2024)
	if b.ReleaseYear < 1980 || b.ReleaseYear > 2024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tahun rilis harus antara 1980 sampai 2024"})
		return
	}

	// Logic Konversi Thickness
	if b.TotalPage > 100 {
		b.Thickness = "tebal"
	} else {
		b.Thickness = "tipis"
	}

	query := `INSERT INTO books (title, description, image_url, release_year, price, total_page, thickness, category_id) 
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`
	
	err := database.DB.QueryRow(query, b.Title, b.Description, b.ImageURL, b.ReleaseYear, b.Price, b.TotalPage, b.Thickness, b.CategoryID).Scan(&b.ID)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan buku: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Buku berhasil ditambahkan", "data": b})
}

// PUT /api/books/:id (Update buku)
func UpdateBook(c *gin.Context) {
	id := c.Param("id")

	// Cek apakah buku ada
	var existID int
	errCheck := database.DB.QueryRow("SELECT id FROM books WHERE id = $1", id).Scan(&existID)
	if errCheck == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data buku tidak tersedia / tidak ditemukan untuk diupdate"})
		return
	}

	var b models.Book
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validasi Tahun Rilis (1980 - 2024)
	if b.ReleaseYear < 1980 || b.ReleaseYear > 2024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tahun rilis harus antara 1980 sampai 2024"})
		return
	}

	// Logic Konversi Thickness
	if b.TotalPage > 100 {
		b.Thickness = "tebal"
	} else {
		b.Thickness = "tipis"
	}

	query := `UPDATE books SET title=$1, description=$2, image_url=$3, release_year=$4, price=$5, total_page=$6, thickness=$7, category_id=$8 WHERE id=$9`
	idInt, _ := strconv.Atoi(id)
	
	_, err := database.DB.Exec(query, b.Title, b.Description, b.ImageURL, b.ReleaseYear, b.Price, b.TotalPage, b.Thickness, b.CategoryID, idInt)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate buku"})
		return
	}

	b.ID = idInt
	c.JSON(http.StatusOK, gin.H{"message": "Buku berhasil diupdate", "data": b})
}

// DELETE /api/books/:id (Hapus buku)
func DeleteBook(c *gin.Context) {
	id := c.Param("id")

	// Cek apakah buku ada
	var existID int
	errCheck := database.DB.QueryRow("SELECT id FROM books WHERE id = $1", id).Scan(&existID)
	if errCheck == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data buku tidak tersedia / tidak ditemukan untuk dihapus"})
		return
	}

	_, err := database.DB.Exec("DELETE FROM books WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus buku"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Buku berhasil dihapus"})
}