package config

import (
	"context"
	"log"
	"os"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// menyimpan satu instance client agar tidak buat koneksi baru terus-menerus
// ini padanan useCache: true di Express.js
var (
	client *mongo.Client // menyimpan 1 koneksi MongoDB yang akan dipakai berulang-ulang. Bertipe pointer karena koneksi database adalah objek besar yang tidak perlu dicopy.
	once   sync.Once     // memastikan ConnectDB hanya dijalankan sekali, sehingga hanya ada satu koneksi MongoDB yang dibuat. Ini penting untuk performa dan resource management.
)

func ConnectDB() *mongo.Client {
	once.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second) // timeout untuk koneksi MongoDB, agar tidak menggantung jika server MongoDB tidak merespon
		defer cancel()                                                           //memastikan alarm selalu dimatikan setelah fungsi selesai agar tidak ada memory leak.

		var err error
		client, err = mongo.Connect(ctx, options.Client().ApplyURI(os.Getenv("MONGO_URI"))) // membuat koneksi ke MongoDB menggunakan URI dari environment variable. ApplyURI adalah cara yang disediakan oleh driver MongoDB untuk mengkonfigurasi koneksi dengan string URI.
		if err != nil {
			log.Fatal("Error connecting to MongoDB:", err)
		}

		// ping untuk memastikan koneksi berhasil
		if err := client.Ping(ctx, nil); err != nil {
			log.Fatal("Error pinging MongoDB:", err)
		}
	})

	return client
}

// GetCollection — dynamic collection, padanan DynamicModel di Express.js kamu
// dbName dan collectionName ditentukan dari handler
func GetCollection(dbName, collectionName string) *mongo.Collection {
	if client == nil {
		log.Fatal("MongoDB client is not initialized. Call ConnectDB() first.")
	}
	return client.Database(dbName).Collection(collectionName)
}
