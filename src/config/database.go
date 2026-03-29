package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB adalah variabel global untuk menyimpan koneksi database kita
var DB *gorm.DB

// ConnectDB adalah fungsi untuk memulai koneksi ke PostgreSQL
func ConnectDB() {
	// 1. Memuat variabel dari file .env (Sesuai best practice: hindari hardcode)
	err := godotenv.Load()
	if err != nil {
		log.Println("Peringatan: File .env tidak ditemukan, menggunakan environment system")
	}

	// 2. Mengambil nilai kredensial dari environment
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	// 3. Merakit string koneksi (DSN)
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta", 
		host, user, password, dbname, port)

	// 4. Membuka koneksi menggunakan GORM
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal terkoneksi ke database! Error: ", err)
	}

	fmt.Println("🚀 Koneksi ke database PostgreSQL berhasil terjalin via Docker Network!")

	// 5. Menyimpan koneksi ke variabel global
	DB = database
}