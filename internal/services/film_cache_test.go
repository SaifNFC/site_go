package services

import (
	"errors"
	"testing"
	"time"

	"demo/internal/models"
)

func TestCacheFilms(t *testing.T) {
	var panne error
	version, chargements := "a", 0
	c := cacheFilms{
		version: func() (string, error) { return version, panne },
		charger: func() ([]models.Film, error) {
			chargements++
			return []models.Film{{ID: uint(chargements)}}, nil
		},
	}
	debut := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	verifier := func(nom string, apres time.Duration, want uint) {
		t.Helper()
		films, err := c.lire(debut.Add(apres))
		if err != nil || films[0].ID != want {
			t.Fatalf("%s : %v, %v, attendu le chargement %d", nom, films, err, want)
		}
		films[0].ID = 99 // ne doit pas modifier le cache
	}

	panne = errors.New("base injoignable")
	if _, err := c.lire(debut); err == nil {
		t.Error("erreur attendue tant que rien n'est en cache")
	}
	panne = nil

	verifier("premier chargement", 0, 1)
	verifier("table inchangée", delaiVerif, 1)
	version = "b"
	verifier("changement pas encore vérifié", delaiVerif+time.Second, 1)
	verifier("table modifiée", 2*delaiVerif, 2)
	version, panne = "c", errors.New("base injoignable")
	verifier("base en panne", 3*delaiVerif, 2)
	panne = nil
	verifier("base revenue", 4*delaiVerif, 3)
}

// Sans repository : la recherche en base ferait échouer le test.
func TestFilmService_GetDuCatalogue(t *testing.T) {
	s := FilmService{cache: &cacheFilms{
		version: func() (string, error) { return "a", nil },
		charger: func() ([]models.Film, error) { return []models.Film{{ID: 1}, {ID: 2, Titre: "Alien"}}, nil },
	}}
	if f, err := s.GetDuCatalogue(2); err != nil || f.Titre != "Alien" {
		t.Errorf("film = %v, %v, attendu Alien", f, err)
	}
}
