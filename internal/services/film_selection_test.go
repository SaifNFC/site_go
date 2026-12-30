package services

import (
	"testing"
	"time"

	"demo/internal/models"
)

func TestSeanceDuJour(t *testing.T) {
	films := []models.Film{{ID: 1}, {ID: 2}, {ID: 3}}
	matin := time.Date(2026, 12, 30, 0, 5, 0, 0, time.UTC)
	soir := time.Date(2026, 12, 30, 23, 55, 0, 0, time.UTC)
	lendemain := matin.AddDate(0, 0, 1)

	if a, b := SeanceDuJour(films, matin).ID, SeanceDuJour(films, soir).ID; a != b {
		t.Errorf("film différent dans la même journée : %d puis %d", a, b)
	}
	if a, b := SeanceDuJour(films, matin).ID, SeanceDuJour(films, lendemain).ID; a == b {
		t.Errorf("même film deux jours de suite : %d", a)
	}
	if f := SeanceDuJour(nil, matin); f != nil {
		t.Errorf("film = %v, attendu nil pour un catalogue vide", f)
	}
}

func TestMemeGenre(t *testing.T) {
	alien := models.Film{ID: 1, GenrePrincipal: "Horreur"}
	films := []models.Film{
		alien,
		{ID: 2, GenrePrincipal: "Action", GenresSecondaires: []string{"Horreur"}},
		{ID: 3, GenrePrincipal: "Horreur"},
		{ID: 4, GenrePrincipal: "Horreur"},
		{ID: 5},
	}

	got := MemeGenre(films, alien, 4)
	if len(got) != 3 || got[0].ID != 3 || got[1].ID != 4 || got[2].ID != 2 {
		t.Errorf("films = %v, attendu 3 et 4 (même principal) puis 2 (secondaire)", got)
	}
	if got := MemeGenre(films, alien, 1); len(got) != 1 {
		t.Errorf("%d films, attendu 1 au maximum", len(got))
	}
	if got := MemeGenre(films, models.Film{ID: 5}, 4); got != nil {
		t.Errorf("films = %v, attendu aucun pour un film sans genre", got)
	}
}
