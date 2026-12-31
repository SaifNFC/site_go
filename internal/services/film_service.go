package services

import (
	"errors"
	"slices"
	"time"

	"demo/internal/models"
	"demo/internal/repository"
)

var ErrTMDBIDAlreadyExists = errors.New("un film avec cet identifiant TMDB existe déjà")

const (
	defaultLimit = 20
	maxLimit     = 100
)

type FilmService struct {
	filmRepo *repository.FilmRepository
	cache    *cacheFilms
}

func NewFilmService(filmRepo *repository.FilmRepository) *FilmService {
	return &FilmService{filmRepo: filmRepo, cache: &cacheFilms{version: filmRepo.Version, charger: filmRepo.FindAllSorted}}
}

func (s *FilmService) Create(film *models.Film) error {
	if _, err := s.filmRepo.FindByTMDBID(film.TMDBID); err == nil {
		return ErrTMDBIDAlreadyExists
	} else if !errors.Is(err, repository.ErrFilmNotFound) {
		return err
	}

	return s.filmRepo.Create(film)
}

func (s *FilmService) Get(id uint) (*models.Film, error) {
	return s.filmRepo.FindByID(id)
}

func (s *FilmService) List(page, limit int) ([]models.Film, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > maxLimit {
		limit = defaultLimit
	}
	offset := (page - 1) * limit

	return s.filmRepo.FindAll(limit, offset)
}

// Catalogue renvoie tous les films, triés par année puis par titre, avec jusqu'à
// delaiVerif de retard sur la base.
func (s *FilmService) Catalogue() ([]models.Film, error) {
	return s.cache.lire(time.Now())
}

// GetDuCatalogue cherche le film dans le catalogue en mémoire, puis en base s'il a été
// ajouté depuis : une fiche s'affiche même si la base ne répond plus.
func (s *FilmService) GetDuCatalogue(id uint) (*models.Film, error) {
	films, err := s.Catalogue()
	if err != nil {
		return nil, err
	}
	if i := slices.IndexFunc(films, func(f models.Film) bool { return f.ID == id }); i >= 0 {
		return &films[i], nil
	}
	return s.Get(id)
}

func (s *FilmService) Update(film *models.Film) error {
	current, err := s.filmRepo.FindByID(film.ID)
	if err != nil {
		return err
	}
	// Ces champs viennent de la sync TMDB, pas de l'API : sans ça, un PUT les effacerait.
	film.Themes = current.Themes
	film.Saga = current.Saga
	film.Pays = current.Pays
	film.Realisateurs = current.Realisateurs
	film.Duree = current.Duree
	film.NoteTMDB = current.NoteTMDB
	if film.GenrePrincipal == "" {
		film.GenrePrincipal = current.GenrePrincipal
		film.GenresSecondaires = current.GenresSecondaires
	}

	existing, err := s.filmRepo.FindByTMDBID(film.TMDBID)
	if err == nil && existing.ID != film.ID {
		return ErrTMDBIDAlreadyExists
	} else if err != nil && !errors.Is(err, repository.ErrFilmNotFound) {
		return err
	}

	return s.filmRepo.Update(film)
}

func (s *FilmService) Delete(id uint) error {
	return s.filmRepo.Delete(id)
}
