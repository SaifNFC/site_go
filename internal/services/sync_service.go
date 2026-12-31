package services

import (
	"errors"
	"slices"
	"strconv"

	"demo/internal/models"
	"demo/internal/repository"
	"demo/internal/tmdb"
)

// genresPrincipaux remplace le genre principal, par identifiant TMDB : TMDB n'en désigne
// pas, et le premier de sa liste n'est pas toujours le bon.
var genresPrincipaux = map[int]string{
	68:     "Science-Fiction", // Brazil
	475557: "Drame",           // Joker
	329865: "Science-Fiction", // Premier Contact
	264660: "Science-Fiction", // Ex Machina
	157336: "Science-Fiction", // Interstellar
	2666:   "Science-Fiction", // Dark City
	335:    "Western",         // Il était une fois dans l'Ouest
	68718:  "Western",         // Django Unchained
	805:    "Horreur",         // Rosemary's Baby
	4232:   "Horreur",         // Scream
	272:    "Action",          // Batman Begins
	862:    "Animation",       // Toy Story
	354912: "Animation",       // Coco
}

// corrigerGenre place le genre voulu en tête, sans perdre les autres.
func corrigerGenre(m *tmdb.Movie) {
	i := slices.IndexFunc(m.Genres, func(g tmdb.Genre) bool { return g.Name == genresPrincipaux[m.ID] })
	if i > 0 {
		voulu := m.Genres[i]
		m.Genres = slices.Insert(slices.Delete(m.Genres, i, i+1), 0, voulu)
	}
}

type SyncService struct {
	tmdbClient *tmdb.Client
	filmRepo   *repository.FilmRepository
}

func NewSyncService(tmdbClient *tmdb.Client, filmRepo *repository.FilmRepository) *SyncService {
	return &SyncService{tmdbClient: tmdbClient, filmRepo: filmRepo}
}

func (s *SyncService) SyncFilm(tmdbID int) (*models.Film, error) {
	movie, err := s.tmdbClient.GetMovie(tmdbID)
	if err != nil {
		return nil, err
	}

	corrigerGenre(movie)

	annee := 0
	if len(movie.ReleaseDate) >= 4 {
		annee, _ = strconv.Atoi(movie.ReleaseDate[:4])
	}

	existing, err := s.filmRepo.FindByTMDBID(tmdbID)
	if err != nil && !errors.Is(err, repository.ErrFilmNotFound) {
		return nil, err
	}

	if existing == nil {
		film := &models.Film{
			TMDBID:            tmdbID,
			Titre:             movie.Title,
			Annee:             annee,
			PosterURL:         movie.PosterPath,
			Synopsis:          movie.Overview,
			GenrePrincipal:    movie.GenrePrincipal(),
			GenresSecondaires: movie.GenresSecondaires(),
			Themes:            movie.Themes(),
			Saga:              movie.Saga(),
			Pays:              movie.Pays,
		}
		if err := s.filmRepo.Create(film); err != nil {
			return nil, err
		}
		return film, nil
	}

	existing.Titre = movie.Title
	existing.Annee = annee
	existing.PosterURL = movie.PosterPath
	existing.Synopsis = movie.Overview
	existing.GenrePrincipal = movie.GenrePrincipal()
	existing.GenresSecondaires = movie.GenresSecondaires()
	existing.Themes = movie.Themes()
	existing.Saga = movie.Saga()
	existing.Pays = movie.Pays
	if err := s.filmRepo.Update(existing); err != nil {
		return nil, err
	}
	return existing, nil
}
