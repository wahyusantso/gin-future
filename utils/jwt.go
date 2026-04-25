package utils

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func GenerateToken(userID string, email string) (string, error) {
	claims := Claims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}

func ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok { // Ensure the signing method is HMAC, pengecek ini penting untuk mencegah serangan "alg=none"
			return nil, errors.New("unexpected signing method")
		}
		return []byte(os.Getenv("JWT_SECRET")), nil
	})

	/*
		isi dari variable token:
		token.Valid  = true          // ✅ hasil verifikasi
		token.Claims = &Claims{      // isi payload JWT
			UserID: 123,
			Email:  "wahyu@example.com",
		}
		token.Method = HS256         // algoritma
		token.Raw    = "eyJ..."      // string JWT asli

		**/

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims) // karena claims ber tipe interface{}, kita harus melakukan type assertion untuk mendapatkan nilai yang sebenarnya
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
