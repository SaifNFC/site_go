package services

import (
	"slices"
	"time"

	"demo/internal/models"
)

// SeanceDuJour choisit le film mis en avant : le même toute la journée, sans
// rien stocker en base. Renvoie nil si le catalogue est vide.
func SeanceDuJour(films []models.Film, jour time.Time) *models.Film {
	if len(films) == 0 {
		return nil
	}
	return &films[jour.YearDay()%len(films)]
}

// MemeGenre renvoie jusqu'à max suggestions, sans film lui-même : d'abord les films
// du même genre principal, puis ceux qui partagent un autre genre.
func MemeGenre(films []models.Film, film models.Film, max int) []models.Film {
	if film.GenrePrincipal == "" {
		return nil
	}
	genres := film.Genres()
	var memePrincipal, genreCommun []models.Film
	for _, f := range films {
		switch {
		case f.ID == film.ID:
		case f.GenrePrincipal == film.GenrePrincipal:
			memePrincipal = append(memePrincipal, f)
		case slices.ContainsFunc(f.Genres(), func(g string) bool { return slices.Contains(genres, g) }):
			genreCommun = append(genreCommun, f)
		}
	}
	res := append(memePrincipal, genreCommun...)
	return res[:min(max, len(res))]
}
