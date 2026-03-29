package main

import (
	"fmt"
	"go-org-api/src/config"
	"go-org-api/src/models"
	"go-org-api/src/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Koneksi ke Database
	config.ConnectDB()

	// 2. Auto Migrate (GORM akan otomatis membuat tabel 'members' di PostgreSQL)
	fmt.Println("Menjalankan proses Auto Migration...")
	config.DB.AutoMigrate(&models.Member{})

	// 3. Inisialisasi framework Gin
	router := gin.Default()

	// 4. Setup Routes
	routes.SetupRoutes(router, config.DB)

	// 5. Jalankan server di port 8080
	fmt.Println("Server berjalan di port :8080")
	router.Run(":8080")
}