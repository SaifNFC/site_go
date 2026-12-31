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
	2899:   "Comédie",         // Astérix & Obélix : Mission Cléopâtre
	553:    "Drame",           // Dogville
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
	242582: "Thriller",        // Night Call
	4638:   "Comédie",         // Hot Fuzz
	207703: "Action",          // Kingsman : Services secrets
	83542:  "Science-Fiction", // Cloud Atlas
	603:    "Science-Fiction", // Matrix
	604:    "Science-Fiction", // Matrix Reloaded
	605:    "Science-Fiction", // Matrix Revolutions
	152601: "Science-Fiction", // Her
	// Genres absents de TMDB, ajoutés ici.
	2291:   "Fantastique",        // L'Échelle de Jacob
	630:    "Fantastique",        // Le Magicien d'Oz
	872:    genreComedieMusicale, // Chantons sous la pluie
	1725:   genreComedieMusicale, // West Side Story
	433:    genreComedieMusicale, // Mary Poppins
	36685:  genreComedieMusicale, // The Rocky Horror Picture Show
	621:    genreComedieMusicale, // Grease
	525:    genreComedieMusicale, // The Blues Brothers
	313369: genreComedieMusicale, // La La Land
	279:    genreBiopic,          // Amadeus
	424694: genreBiopic,          // Bohemian Rhapsody
	423:    genreBiopic,          // Le Pianiste
	22954:  genreBiopic,          // Invictus
	359724: genreBiopic,          // Le Mans 66
	872585: genreBiopic,          // Oppenheimer
	205596: genreBiopic,          // Imitation game
	45269:  genreBiopic,          // Le Discours d'un roi
	76203:  genreBiopic,          // 12 Years a Slave
	132363: genreBiopic,          // Le Majordome
	1955:   genreBiopic,          // Elephant Man
	37799:  genreBiopic,          // The Social Network
	106646: genreBiopic,          // Le Loup de Wall Street
	640:    genreBiopic,          // Arrête-moi si tu peux
	152532: genreBiopic,          // Dallas Buyers Club
	5915:   genreBiopic,          // Into the Wild
	238:    genrePolar,           // Le Parrain
	240:    genrePolar,           // Le Parrain, 2e partie
	242:    genrePolar,           // Le Parrain, 3e partie
	769:    genrePolar,           // Les Affranchis
	524:    genrePolar,           // Casino
	111:    genrePolar,           // Scarface
	6075:   genrePolar,           // L'Impasse
	311:    genrePolar,           // Il était une fois en Amérique
	3131:   genrePolar,           // Gangs of New York
	1422:   genrePolar,           // Les Infiltrés
	598:    genrePolar,           // La Cité de Dieu
	949:    genrePolar,           // Heat
	500:    genrePolar,           // Reservoir Dogs
	680:    genrePolar,           // Pulp Fiction
	184:    genrePolar,           // Jackie Brown
	107:    genrePolar,           // Snatch, tu braques ou tu raques
	161:    genrePolar,           // Ocean's Eleven
	629:    genrePolar,           // Usual Suspects
	968:    genrePolar,           // Un après-midi de chien
	101:    genrePolar,           // Léon
	187:    genrePolar,           // Sin City
	829:    genrePolar,           // Chinatown
	2118:   genrePolar,           // L.A. Confidential
	1949:   genrePolar,           // Zodiac
	11423:  genrePolar,           // Memories of Murder
	275:    genrePolar,           // Fargo
	546554: genrePolar,           // À couteaux tirés
	// Animation pour adultes : classée selon son sujet.
	149:    "Science-Fiction", // Akira
	9323:   "Science-Fiction", // Ghost in the Shell
	12477:  "Drame",           // Le Tombeau des lucioles
	4977:   "Science-Fiction", // Paprika
	10494:  "Thriller",        // Perfect Blue
	16306:  "Science-Fiction", // La Planète sauvage
	734002: "Drame",           // La Jeune Fille et les paysans
}

const (
	// genreAnimation passe en tête par défaut : TMDB classe La Belle et la Bête en Romance.
	genreAnimation       = "Animation"
	genreComedieMusicale = "Comédie musicale"
	genreBiopic          = "Biopic"
	genrePolar           = "Polar" // remplace Crime, que TMDB donne aussi à The Mask ou Batman
	genreRomance         = "Romance"
)

// genresAjoutes donne un genre secondaire absent chez TMDB, par identifiant TMDB.
var genresAjoutes = map[int]string{
	630: genreComedieMusicale, // Le Magicien d'Oz
}

// genresRetires écarte un genre de TMDB trompeur pour les suggestions, par identifiant TMDB.
var genresRetires = map[int]string{
	744: genreRomance, // Top Gun : rapproché d'In the Mood for Love
}

// corrigerGenre place en tête le genre de genresPrincipaux, ajouté s'il est absent chez
// TMDB, ou à défaut Animation si le film en fait partie. Les autres genres suivent.
func corrigerGenre(m *tmdb.Movie) {
	if retire, ok := genresRetires[m.ID]; ok {
		m.Genres = slices.DeleteFunc(m.Genres, func(g tmdb.Genre) bool { return g.Name == retire })
	}
	voulu, ok := genresPrincipaux[m.ID]
	if !ok {
		placerEnTete(m, genreAnimation)
		return
	}
	if ajoute, ok := genresAjoutes[m.ID]; ok {
		m.Genres = slices.Insert(m.Genres, 0, tmdb.Genre{Name: ajoute})
	}
	if voulu == genreComedieMusicale {
		// Sinon Romance, souvent en 3e position, sortirait des genres secondaires.
		placerEnTete(m, genreRomance)
	}
	if !placerEnTete(m, voulu) {
		m.Genres = slices.Insert(m.Genres, 0, tmdb.Genre{Name: voulu})
	}
}

// placerEnTete renvoie false si le film n'a pas ce genre.
func placerEnTete(m *tmdb.Movie, nom string) bool {
	i := slices.IndexFunc(m.Genres, func(g tmdb.Genre) bool { return g.Name == nom })
	if i < 0 {
		return false
	}
	genre := m.Genres[i]
	m.Genres = slices.Insert(slices.Delete(m.Genres, i, i+1), 0, genre)
	return true
}

// genresMasques deviennent des thèmes cachés : Familial décrit un public, Histoire un
// cadre, Mystère une ambiance, Musique et Crime un sujet, pas un genre.
var genresMasques = []string{"Familial", "Histoire", "Mystère", "Musique", "Crime"}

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
			Realisateurs:      movie.Realisateurs(),
			Duree:             movie.Duree,
			NoteTMDB:          movie.Note,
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
	existing.Realisateurs = movie.Realisateurs()
	existing.Duree = movie.Duree
	existing.NoteTMDB = movie.Note
	if err := s.filmRepo.Update(existing); err != nil {
		return nil, err
	}
	return existing, nil
}
