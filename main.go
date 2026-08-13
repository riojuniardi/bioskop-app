package main

import (
	"context"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type Bioskop struct {
	ID     int     `json:"id"`
	Nama   string  `json:"nama" binding:"required"`
	Lokasi string  `json:"lokasi" binding:"required"`
	Rating float64 `json:"rating"`
}

var db *pgx.Conn

func main() {
	var err error

	host := "localhost"
	port := 5432
	user := "postgres"
	password := "postgres"
	dbname := "bioskopdb"

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", user, password, host, port, dbname)

	db, err = pgx.Connect(context.Background(), dsn)
	if err != nil {
		log.Fatalf("Gagal terhubung ke database: %v\n", err)
	}
	defer db.Close(context.Background())

	fmt.Println("Berhasil terhubung ke database PostgreSQL!")

	r := gin.Default()

	r.POST("/bioskop", tambahBioskop)

	log.Println("Server berjalan di http://localhost:8080")
	r.Run(":8080")
}

func tambahBioskop(c *gin.Context) {
	var input Bioskop

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{
			"error": "Validasi gagal: Nama dan Lokasi wajib diisi.",
		})
		return
	}

	query := `INSERT INTO bioskop (nama, lokasi, rating) VALUES ($1, $2, $3) RETURNING id`

	var newID int
	err := db.QueryRow(context.Background(), query, input.Nama, input.Lokasi, input.Rating).Scan(&newID)
	if err != nil {
		c.JSON(500, gin.H{
			"error":   "Gagal menyimpan data ke database",
			"details": err.Error(),
		})
		return
	}

	input.ID = newID

	c.JSON(201, gin.H{
		"message": "Bioskop berhasil ditambahkan",
		"data":    input,
	})
}
