package handlers

import (
	"context"
	"gin-future/config"
	"gin-future/models"
	"gin-future/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct{}

func userCollection() *mongo.Collection {
	return config.GetCollection("gin-future", "users")
}

func (h *AuthHandler) Register(c *gin.Context) {
	var input struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		//ShouldBindJson mengembalikan error, jika validasi tidak sesuai dengan struct input dan nil jika lolos validasi
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	col := userCollection()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second) //ctx digunakan untuk mengatur batas waktu operasi database, agar tidak menggantung jika database tidak merespon. Cancel digunakan untuk membatalkan operasi jika sudah selesai atau terjadi error.
	defer cancel()

	var existingUser models.User
	err := col.FindOne(ctx, bson.M{"email": input.Email}).Decode(&existingUser) //mencari user dengan email yang sama di database. Jika ditemukan, existingUser akan terisi dan err akan nil. Jika tidak ditemukan, err akan berisi error "mongo: no documents in result".
	//decode digunakan untuk mengisi struct existingUser dengan data yang ditemukan di database. bson.M adalah tipe data untuk query MongoDB, di sini kita mencari dokumen dengan field "email" yang sama dengan input.Email.
	if err == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "email already exists",
		})
		return
	}
	/*
		bcrypt.GenerateFromPassword menerima 2 parameter dan mengembalikan 2 nilai.
		[]byte(input.Password) -> mengkonversi string password menjadi byte slice, karena fungsi ini membutuhkan input dalam bentuk byte slice.
		bcrypt.DefaultCost -> adalah tingkat kompleksitas hashing yang digunakan, semakin tinggi nilainya, semakin aman tetapi juga semakin lambat proses hashingnya. DefaultCost biasanya sudah cukup untuk kebanyakan kasus.
		return value:
		-hashedPassword ->hasil hashing
		-err -> error jika terjadi kesalahan selama proses hashing, nil jika berhasil
	**/
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	user := models.User{
		Name:     input.Name,
		Email:    input.Email,
		Password: string(hashedPassword),
	}

	result, err := col.InsertOne(ctx, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "register success",
		"id":      result.InsertedID,
		"name":    user.Name,
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var input struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	col := userCollection()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.User
	if err := col.FindOne(ctx, bson.M{"email": input.Email}).Decode(&user); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	token, err := utils.GenerateToken(user.ID.Hex(), user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "login success",
		"token":   token,
	})
}
