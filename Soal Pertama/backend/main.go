package main

import (
	"backend/config"
	"backend/controllers"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Koneksi DB
	config.ConnectDB()

	r := gin.Default()

	// 2. MIDDLEWARE CORS (WAJIB ADA agar OPTIONS tidak 404)
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// 3. ROUTES
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Ready!"})
	})

	r.GET("/mahasiswa", controllers.GetMahasiswas)
	r.POST("/mahasiswa", controllers.CreateMahasiswa)

	// 4. RUN
	fmt.Println("Server is flying on port 8080...")
	r.Run(":8080")
}