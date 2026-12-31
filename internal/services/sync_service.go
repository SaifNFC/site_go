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
	597:    "Romance",         // Titanic
	289:    "Romance",         // Casablanca
	770:    "Romance",         // Autant en emporte le vent
	843:    "Romance",         // In the Mood for Love
	76:     "Romance",         // Before Sunrise
	88:     "Romance",         // Dirty Dancing
	639:    "Romance",         // Quand Harry rencontre Sally
	313369: "Romance",         // La La Land
	2899:   "Comédie",         // Astérix & Obélix : Mission Cléopâtre
	553:    "Drame",           // Dogville
	841:    "Science-Fiction", // Dune (1984)
	1946:   "Science-Fiction", // eXistenZ
	644:    "Science-Fiction", // A.I. Intelligence artificielle
	6114:   "Horreur",         // Dracula (1992)
	1700:   "Thriller",        // Misery
	665:    "Aventure",        // Ben-Hur
	967:    "Aventure",        // Spartacus
	28:     "Guerre",          // Apocalypse Now
	600:    "Guerre",          // Full Metal Jacket
	792:    "Guerre",          // Platoon
	11778:  "Guerre",          // Voyage au bout de l'enfer
	826:    "Guerre",          // Le Pont de la rivière Kwaï
	25237:  "Guerre",          // Requiem pour un massacre
	17295:  "Guerre",          // La Bataille d'Alger
	426:    "Thriller",        // Sueurs froides
	419430: "Horreur",         // Get Out
	// Animation pour adultes : classée selon son sujet.
	149:    "Science-Fiction", // Akira
	9323:   "Science-Fiction", // Ghost in the Shell
	12477:  "Drame",           // Le Tombeau des lucioles
	4977:   "Science-Fiction", // Paprika
	10494:  "Thriller",        // Perfect Blue
	16306:  "Science-Fiction", // La Planète sauvage
	734002: "Drame",           // La Jeune Fille et les paysans
}

// genreAnimation passe en tête par défaut : TMDB classe La Belle et la Bête en Romance.
const genreAnimation = "Animation"

// corrigerGenre place en tête le genre de genresPrincipaux, ou à défaut Animation si le
// film en fait partie, sans perdre les autres genres.
func corrigerGenre(m *tmdb.Movie) {
	voulu, ok := genresPrincipaux[m.ID]
	if !ok {
		voulu = genreAnimation
	}
	i := slices.IndexFunc(m.Genres, func(g tmdb.Genre) bool { return g.Name == voulu })
	if i > 0 {
		genre := m.Genres[i]
		m.Genres = slices.Insert(slices.Delete(m.Genres, i, i+1), 0, genre)
	}
}

// genresMasques deviennent des thèmes cachés : Familial décrit un public, Histoire un
// cadre et Mystère une ambiance, pas un genre.
var genresMasques = []string{"Familial", "Histoire", "Mystère"}

// masquerGenres garde toujours au moins un genre au film.
func masquerGenres(m *tmdb.Movie) {
	for _, masque := range genresMasques {
		i := slices.IndexFunc(m.Genres, func(g tmdb.Genre) bool { return g.Name == masque })
		if i >= 0 && len(m.Genres) > 1 {
			m.Genres = slices.Delete(m.Genres, i, i+1)
			m.Keywords.Keywords = append(m.Keywords.Keywords, tmdb.Keyword{Name: masque})
		}
	}
}

// titresCorriges remplace un titre français de TMDB, par identifiant TMDB.
var titresCorriges = map[int]string{
	81: "Nausicaä de la vallée du vent", // "Le Vaisseau fantôme" chez TMDB
}

func corrigerTitre(m *tmdb.Movie) {
	if titre, ok := titresCorriges[m.ID]; ok {
		m.Title = titre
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

	masquerGenres(movie)
	corrigerGenre(movie)
	corrigerTitre(movie)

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
