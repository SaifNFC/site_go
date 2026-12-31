package services

import (
	"errors"
	"testing"
	"time"

	"demo/internal/models"
)

func TestCacheFilms(t *testing.T) {
	appels := 0
	var panne error
	c := cacheFilms{charger: func() ([]models.Film, error) {
		appels++
		if panne != nil {
			return nil, panne
		}
		return []models.Film{{ID: uint(appels)}}, nil
	}}
	debut := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

	panne = errors.New("base injoignable")
	if _, err := c.lire(debut); err == nil {
		t.Error("erreur attendue tant que rien n'est en cache")
	}
	panne = nil

	films, err := c.lire(debut)
	if err != nil || films[0].ID != 2 {
		t.Fatalf("premier chargement : %v, %v", films, err)
	}
	films[0].ID = 99
	if films, _ = c.lire(debut.Add(dureeCache)); films[0].ID != 2 || appels != 2 {
		t.Errorf("cache relu ou modifié : %v, %d appels", films, appels)
	}
	if films, _ = c.lire(debut.Add(dureeCache + time.Second)); films[0].ID != 3 {
		t.Errorf("cache expiré non rechargé : %v", films)
	}

	panne = errors.New("base injoignable")
	if films, err = c.lire(debut.Add(3 * dureeCache)); err != nil || films[0].ID != 3 {
		t.Errorf("base en panne : %v, %v, attendu l'ancien catalogue", films, err)
	}
}
