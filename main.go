package main

import (
	"absensi-uas/config"
	"absensi-uas/controllers"
	"absensi-uas/middleware"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// untuk Koneksi ke MySQL Laragon + AutoMigrate 3 Tabel + Seeder
	config.ConnectDatabase()

	// 2. Setup Router Gin
	r := gin.Default()
	r.LoadHTMLGlob("templates/*.html")

	// 3. Route Publik (Login & Register)
	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/login")
	})
	r.GET("/login", controllers.ShowLogin)
	r.POST("/login", controllers.LoginProcess)
	r.POST("/register", controllers.RegisterProcess)
	r.GET("/logout", controllers.Logout)

	// 4. Route Terproteksi Middleware Auth
	auth := r.Group("/")
	auth.Use(middleware.AuthRequired())
	{
		auth.GET("/dashboard", controllers.Dashboard)

		auth.GET("/mahasiswa", controllers.MahasiswaIndex)
		auth.POST("/mahasiswa/create", controllers.MahasiswaCreate)
		auth.POST("/mahasiswa/update/:id", controllers.MahasiswaUpdate)
		auth.POST("/mahasiswa/delete/:id", controllers.MahasiswaDelete)

		auth.GET("/absensi", controllers.AbsensiPage)
		auth.POST("/absensi/submit", controllers.AbsensiSubmit)
	}

	fmt.Println("server berjalan di: http://localhost:8080")
	r.Run(":8080")
}