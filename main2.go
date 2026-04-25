package main

/*
Mendeklarasikan bahwa file ini adalah package utama. Di Go, program yang bisa dieksekusi langsung wajib menggunakan package main
**/

import "github.com/gin-gonic/gin" // library Gin ke dalam program. Setelah di-import, kita bisa menggunakan semua fitur Gin menggunakan prefix gin.

func main2() {
	router := gin.Default()
	/*
		Membuat instance router/engine Gin dan disimpan ke variabel router. gin.Default() sudah otomatis menyertakan dua middleware bawaan:
		- Logger → mencatat setiap request yang masuk ke terminal
		- Recovery → mencegah aplikasi crash jika terjadi panic
	**/

	/*
		gin.Context adalah sebuah struct dari Gin yang membawa semua informasi tentang satu siklus request-response
		seperti req dan res di express.js
		**/
	router.GET("/greeting", func(c *gin.Context) {
		c.JSON(200, gin.H{ // gin.H = hash map { key: string → value: any }
			"status":  200,
			"success": true,
			"message": "Golang The Future!!!",
		})
	})
	router.Run(":3000") // custom port, defaultnya 8080
}
