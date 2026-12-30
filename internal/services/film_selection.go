package services

import (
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

// MemeGenre renvoie jusqu'à max films du même genre que film, sans film lui-même.
func MemeGenre(films []models.Film, film models.Film, max int) []models.Film {
	if film.GenrePrincipal == "" {
		return nil
	}
	var res []models.Film
	for _, f := range films {
		if len(res) >= max {
			break
		}
		if f.ID != film.ID && f.GenrePrincipal == film.GenrePrincipal {
			res = append(res, f)
		}
	}
	return res
}
