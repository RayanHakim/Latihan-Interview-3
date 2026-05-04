package config

import (
	"fmt"
	"log"

	// Mengimpor package models untuk keperluan AutoMigrate
	"backend/models" 

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB adalah variabel global untuk akses database di package lain
var DB *gorm.DB

func ConnectDB() {
	// Konfigurasi database PostgreSQL lokal
	host := "localhost"
	user := "postgres"
	password := "admin" 
	dbName := "db_mahasiswa"
	port := "5432"

	// Data Source Name (DSN) untuk koneksi GORM
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta",
		host, user, password, dbName, port)

	// Membuka koneksi ke database
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("Gagal koneksi ke database:", err)
	}

	fmt.Println("Koneksi Database Berhasil!")
	
	// 1. Simpan koneksi ke variabel global DB
	DB = database

	// 2. Jalankan AutoMigrate
	// Ini akan otomatis membuat/memperbarui tabel 'mahasiswas' dan 'jurusans'
	err = DB.AutoMigrate(&models.Mahasiswa{}, &models.Jurusan{})
	if err != nil {
		fmt.Println("Gagal migrasi database:", err)
	} else {
		fmt.Println("Auto Migration Berhasil!")
	}
}