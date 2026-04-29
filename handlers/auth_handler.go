package handlers

import (
	"context"
	"gin-future/config"
	"gin-future/logger"
	"gin-future/models"
	"gin-future/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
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
		logger.Warn("register validation failed",
			zap.String("Error", err.Error()),
			zap.String("ip", c.ClientIP()),
		)
		//ShouldBindJson mengembalikan error, jika validasi tidak sesuai dengan struct input dan nil jika lolos validasi
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	col := userCollection()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second) //ctx digunakan untuk mengatur batas waktu operasi database, agar tidak menggantung jika database tidak merespon. Cancel digunakan untuk membatalkan operasi jika sudah selesai atau terjadi error.
	defer cancel()                                                          //defer digunakan untuk memastikan cancel() dipanggil setelah fungsi selesai, sehingga sumber daya yang digunakan oleh ctx dapat dibersihkan dengan benar. Ini penting untuk mencegah kebocoran sumber daya jika terjadi error atau operasi selesai lebih cepat dari batas waktu yang ditentukan.

	var existingUser models.User
	err := col.FindOne(ctx, bson.M{"email": input.Email}).Decode(&existingUser) //mencari user dengan email yang sama di database. Jika ditemukan, existingUser akan terisi dan err akan nil. Jika tidak ditemukan, err akan berisi error "mongo: no documents in result".
	//decode digunakan untuk mengisi struct existingUser dengan data yang ditemukan di database. bson.M adalah tipe data untuk query MongoDB, di sini kita mencari dokumen dengan field "email" yang sama dengan input.Email.
	if err == nil {
		logger.Warn("register failed - email exists", zap.String("email", input.Email))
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
		logger.Error("failed to hash password",
			zap.String("error", err.Error()),
		)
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
		logger.Error("failed to create user",
			zap.String("error", err.Error()),
			zap.String("email", input.Email),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	logger.Info("user registered",
		zap.Any("id", result.InsertedID),
		zap.String("email", input.Email),
	)

	c.JSON(http.StatusCreated, gin.H{
		"message": "register success",
		"id":      result.InsertedID,
		"name":    user.Name,
	})
}

// Login — update: sekarang return access token + refresh token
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
		logger.Warn("login failed - user not found",
			zap.String("email", input.Email),
			zap.String("ip", c.ClientIP()),
		)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		logger.Warn("login failed - invalid password",
			zap.String("email", input.Email),
			zap.String("ip", c.ClientIP()),
		)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	token, err := utils.GenerateToken(user.ID.Hex(), user.Email)
	if err != nil {
		logger.Error("failed to generate token",
			zap.String("error", err.Error()),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	// generate refresh token
	refreshToken, err := utils.GenerateRefreshToken(user.ID.Hex())
	if err != nil {
		logger.Error("failed to generate refresh token", zap.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	// simpan refresh token ke database
	_, err = col.UpdateOne(ctx,
		bson.M{"_id": user.ID},
		bson.M{"$set": bson.M{"refresh_token": refreshToken}},
	)

	if err != nil {
		logger.Error("failed to save refresh token", zap.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save token"})
		return
	}

	logger.Info("user login success",
		zap.String("email", input.Email),
		zap.String("ip", c.ClientIP()),
	)

	c.JSON(http.StatusOK, gin.H{
		"message":       "login success",
		"token":         token,
		"refresh_token": refreshToken,
	})
}

// Refresh — tukar refresh token dengan access token baru
func (h *AuthHandler) Refresh(c *gin.Context) {
	var input struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	//validasi refresh token
	claims, err := utils.ValidateRefreshToken(input.RefreshToken)
	if err != nil {
		logger.Warn("invalid refresh token", zap.String("error", err.Error()))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired refresh token"})
		return
	}

	// cek refresh token di database — pastikan belum di-logout
	col := userCollection()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	userID, _ := primitive.ObjectIDFromHex(claims.UserID) //konversi string userID dari claims menjadi ObjectID untuk query database
	var user models.User
	err = col.FindOne(ctx, bson.M{
		"_id":           userID,
		"refresh_token": input.RefreshToken, // ← harus cocok dengan yang di DB
	}).Decode(&user)

	if err != nil {
		logger.Warn("refresh token not found in db", zap.String("user_id", claims.UserID))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "refresh token invalid or already used"})
		return
	}

	// generate access token baru
	newAccessToken, err := utils.GenerateToken(user.ID.Hex(), user.Email)
	if err != nil {
		logger.Error("failed to generate new access token", zap.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	// generate refresh token baru (rotate refresh token)
	newRefreshToken, err := utils.GenerateRefreshToken(user.ID.Hex())
	if err != nil {
		logger.Error("failed to generate new refresh token", zap.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	// update refresh token di database
	col.UpdateOne(ctx,
		bson.M{"_id": user.ID},
		bson.M{"$set": bson.M{"refresh_token": newRefreshToken}},
	)

	logger.Info("token refreshed", zap.String("user_id", claims.UserID))

	c.JSON(http.StatusOK, gin.H{
		"access_token":  newAccessToken,
		"refresh_token": newRefreshToken,
	})
}

// Logout — hapus refresh token dari database
func (h *AuthHandler) Logout(c *gin.Context) {
	userID := c.GetString("userID") // dari auth middleware

	col := userCollection()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	id, _ := primitive.ObjectIDFromHex(userID)
	col.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$unset": bson.M{"refresh_token": ""}}, //hapus field refresh_token
	)

	logger.Info("user logout", zap.String("user_id", userID))
	c.JSON(http.StatusOK, gin.H{"message": "logout success"})
}
