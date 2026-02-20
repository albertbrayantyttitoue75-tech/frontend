package database

import (
	"fmt"
	"log"
	"os"

	"inco/models"
	model_todo "inco/models_todo"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB est la variable globale pour la connexion à PostgreSQL
var DB *gorm.DB

// Connect initialise la connexion à la base et lance les migrations
func Connect() {
	// Charger le fichier .env
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠️ .env non trouvé, vérifie ton fichier")
	}

	// Récupérer les variables séparées
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	sslmode := os.Getenv("DB_SSLMODE")

	// Vérifier que toutes les variables sont définies
	if host == "" || port == "" || user == "" || password == "" || dbname == "" || sslmode == "" {
		log.Fatal("❌ Une ou plusieurs variables DB ne sont pas définies dans .env")
	}

	// Construire le DSN PostgreSQL (compatible GORM)
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		host, user, password, dbname, port, sslmode,
	)

	// Connexion avec GORM
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Échec de la connexion à la base :", err)
	}
	fmt.Println("✅ Connexion à PostgreSQL réussie !")

	// Lancer les migrations automatiques
	err = db.AutoMigrate(&models.User{}, &model_todo.Todo{})
	if err != nil {
		log.Fatal("Erreur lors des migrations :", err)
	}
	fmt.Println("✅ Migrations réussies !")

	// Stocker la connexion dans la variable globale
	DB = db
}
