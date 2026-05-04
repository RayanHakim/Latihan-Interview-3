package controllers

import (
	"backend/config"
	"backend/models"
	"net/http"
	"github.com/gin-gonic/gin"
)

func GetMahasiswas(c *gin.Context) {
	var mahasiswas []models.Mahasiswa
	config.DB.Find(&mahasiswas)
	c.JSON(http.StatusOK, mahasiswas)
}

func CreateMahasiswa(c *gin.Context) {
	var input models.Mahasiswa
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.DB.Create(&input)
	c.JSON(http.StatusOK, input)
}