package database

import (
	"fmt"
	"log"

	"santrikoding/backend-api/config"
	"santrikoding/backend-api/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// DB is the shared database handle used by the rest of the application.
var DB *gorm.DB

// InitDB connects to MySQL and migrates the models.
func InitDB() {
	// Read the database settings from .env.
	v_db_user := config.GetEnv("DB_USER", "root")
	v_db_pass := config.GetEnv("DB_PASS", "")
	v_db_host := config.GetEnv("DB_HOST", "localhost")
	v_db_port := config.GetEnv("DB_PORT", "3306")
	v_db_name := config.GetEnv("DB_NAME", "")

	// Build the MySQL data source name.
	v_dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", v_db_user, v_db_pass, v_db_host, v_db_port, v_db_name)

	// Open the connection.
	var v_err error
	DB, v_err = gorm.Open(mysql.Open(v_dsn), &gorm.Config{})
	if v_err != nil {
		log.Fatal("Failed to connect to database:", v_err)
	}

	fmt.Println("Database connected successfully!")

	// Create or update the tables from the models.
	v_err = DB.AutoMigrate(&models.User{}) // Add other models here when needed.
	if v_err != nil {
		log.Fatal("Failed to migrate database:", v_err)
	}

	fmt.Println("Database migrated successfully!")
}
