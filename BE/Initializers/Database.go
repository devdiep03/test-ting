package Initializers

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectToDB() {
	var err error
	dsn := os.Getenv("DATABASE_URL")
	
	if dsn == "" {
		// Fallback to individual env variables
		host := os.Getenv("DB_HOST")
		user := os.Getenv("DB_USER")
		password := os.Getenv("DB_PASSWORD")
		dbname := os.Getenv("DB_NAME")
		port := os.Getenv("DB_PORT")
		sslmode := os.Getenv("DB_SSLMODE")

		// Validate required environment variables
		if host == "" || user == "" || dbname == "" || port == "" {
			log.Fatal(`❌ Database configuration missing!

Please create a .env file in the BE folder with:

DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=kol_database
DB_PORT=5432
DB_SSLMODE=disable

Or use a single DATABASE_URL:
DATABASE_URL=postgres://user:password@host:port/database?sslmode=disable
`)
		}

		if sslmode == "" {
			sslmode = "disable"
		}

		dsn = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s", 
			host, user, password, dbname, port, sslmode)
	}

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	
	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}
	
	log.Println("✅ Database connected successfully")
}
