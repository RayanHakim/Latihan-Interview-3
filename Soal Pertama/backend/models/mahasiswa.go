package models

import "gorm.io/gorm"

// Mahasiswa adalah model untuk tabel mahasiswas
type Mahasiswa struct {
	gorm.Model
	Nama      string  `json:"nama"`
	NIM       string  `json:"nim" gorm:"unique"`
	JurusanID uint    `json:"jurusan_id"`
	Jurusan   Jurusan `gorm:"foreignKey:JurusanID"`
}

// Jurusan adalah model untuk tabel jurusans
type Jurusan struct {
	gorm.Model
	NamaJurusan string `json:"nama_jurusan"`
}