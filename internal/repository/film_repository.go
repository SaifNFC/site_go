package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"demo/internal/models"
)

var ErrFilmNotFound = errors.New("film introuvable")

type FilmRepository struct {
	db *gorm.DB
}

func NewFilmRepository(db *gorm.DB) *FilmRepository {
	return &FilmRepository{db: db}
}

func (r *FilmRepository) Create(film *models.Film) error {
	if err := r.db.Create(film).Error; err != nil {
		return fmt.Errorf("création film: %w", err)
	}
	return nil
}

func (r *FilmRepository) FindByID(id uint) (*models.Film, error) {
	var film models.Film
	if err := r.db.First(&film, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrFilmNotFound
		}
		return nil, fmt.Errorf("recherche film par id: %w", err)
	}
	return &film, nil
}

func (r *FilmRepository) FindByTMDBID(tmdbID int) (*models.Film, error) {
	var film models.Film
	if err := r.db.Where("tmdb_id = ?", tmdbID).First(&film).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrFilmNotFound
		}
		return nil, fmt.Errorf("recherche film par tmdb_id: %w", err)
	}
	return &film, nil
}

func (r *FilmRepository) FindAll(limit, offset int) ([]models.Film, int64, error) {
	var films []models.Film
	var total int64

	if err := r.db.Model(&models.Film{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("comptage films: %w", err)
	}

	if err := r.db.Limit(limit).Offset(offset).Order("id").Find(&films).Error; err != nil {
		return nil, 0, fmt.Errorf("liste films: %w", err)
	}

	return films, total, nil
}

// FindAllSorted renvoie tout le catalogue, sans pagination.
func (r *FilmRepository) FindAllSorted() ([]models.Film, error) {
	var films []models.Film
	if err := r.db.Order("annee, titre").Find(&films).Error; err != nil {
		return nil, fmt.Errorf("catalogue films: %w", err)
	}
	return films, nil
}

// Version renvoie une empreinte de la table, quelques octets au lieu de tout le catalogue.
// PostgreSQL change xmin (la transaction qui a écrit la ligne) à chaque ajout ou
// modification ; le nombre de lignes et la somme suivent aussi les suppressions.
func (r *FilmRepository) Version() (string, error) {
	var version string
	err := r.db.Raw("SELECT count(*) || '-' || coalesce(sum(xmin::text::bigint), 0) FROM films").Scan(&version).Error
	if err != nil {
		return "", fmt.Errorf("version du catalogue: %w", err)
	}
	return version, nil
}

func (r *FilmRepository) Update(film *models.Film) error {
	if err := r.db.Save(film).Error; err != nil {
		return fmt.Errorf("mise à jour film: %w", err)
	}
	return nil
}

func (r *FilmRepository) Delete(id uint) error {
	result := r.db.Delete(&models.Film{}, id)
	if result.Error != nil {
		return fmt.Errorf("suppression film: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrFilmNotFound
	}
	return nil
}
