package config

import (
	"fmt"
	"log"
	"os"
	"sync"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	DB     *gorm.DB
	pgOnce sync.Once
)

func ConnectPostgres() *gorm.DB {
	pgOnce.Do(func() {
		dsn := fmt.Sprintf(
			"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Jakarta",
			os.Getenv("DB_HOST"),
			os.Getenv("DB_PORT"),
			os.Getenv("DB_USER"),
			os.Getenv("DB_PASSWORD"),
			os.Getenv("DB_NAME"),
		)

		var err error
		DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info), //log semua query
		})

		if err != nil {
			log.Fatal("failed to connect Postgresql: ", err)
		}

		log.Println("Terhubung ke PostgreSQL..")
	})

	return DB
}

func GetPostgres() *gorm.DB {
	if DB == nil {
		log.Fatal("PostgreSQL belum terkoneksi, panggil ConnectPostgres() dulu")
	}

	return DB
}
