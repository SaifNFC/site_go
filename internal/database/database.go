package database

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"demo/internal/config"
	"demo/internal/models"
)

func Connect(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN: cfg.DatabaseURL,
		// Le pooler de Neon garde les requêtes préparées d'une connexion à l'autre :
		// après une migration, un SELECT * échoue avec "cached plan must not change result type".
		PreferSimpleProtocol: true,
	}), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("connexion à la base de données: %w", err)
	}

	return db, nil
}

func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&models.User{},
		&models.Film{},
		&models.Note{},
		&models.Watchlist{},
	); err != nil {
		return fmt.Errorf("migration: %w", err)
	}

	return nil
}
