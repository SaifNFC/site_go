package services

import (
	"slices"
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

func ids(films []models.Film) []uint {
	var res []uint
	for _, f := range films {
		res = append(res, f.ID)
	}
	return res
}

func TestMemeEsprit(t *testing.T) {
	matrix := models.Film{ID: 1, GenrePrincipal: "Action", Themes: []string{"dystopia", "messiah", "intense"}}
	films := []models.Film{
		matrix,
		{ID: 2, GenrePrincipal: "Action", Themes: []string{"dystopia"}},                     // genre et thème répandus
		{ID: 3, GenrePrincipal: "Drame", Themes: []string{"messiah"}},                       // thème rare, mais aucun genre commun
		{ID: 4, GenrePrincipal: "Action", Themes: []string{"dystopia"}},                     // égalité avec 2
		{ID: 5, GenrePrincipal: "Drame", Themes: []string{"intense"}},                       // thème ignoré
		{ID: 6, GenrePrincipal: "Comédie", GenresSecondaires: []string{"Action"}},           // un seul point commun
		{ID: 7, GenrePrincipal: "Romance", Themes: []string{"dystopia", "Action", "ville"}}, // "Action" en thème, pas en genre
	}

	if got, want := ids(MemeEsprit(films, matrix, 10)), []uint{2, 4}; !slices.Equal(got, want) {
		t.Errorf("films = %v, attendu %v", got, want)
	}
	if got, want := ids(MemeEsprit(films, matrix, 1)), []uint{2}; !slices.Equal(got, want) {
		t.Errorf("films = %v, attendu %v", got, want)
	}

	sansGenre := models.Film{ID: 8, Themes: []string{"messiah", "dystopia"}}
	if got, want := ids(MemeEsprit(append(films, sansGenre), sansGenre, 1)), []uint{1}; !slices.Equal(got, want) {
		t.Errorf("film sans genre : films = %v, attendu %v", got, want)
	}
}

func TestMemeEsprit_GenresProchesAvantThemeRare(t *testing.T) {
	parrain := models.Film{ID: 1, GenrePrincipal: "Drame", GenresSecondaires: []string{"Crime"}, Themes: []string{"love at first sight"}}
	films := []models.Film{
		parrain,
		{ID: 2, GenrePrincipal: "Fantastique", GenresSecondaires: []string{"Drame", "Romance"}, Themes: []string{"love at first sight"}},
		{ID: 3, GenrePrincipal: "Drame", GenresSecondaires: []string{"Crime"}},
		{ID: 4, GenrePrincipal: "Crime"},
		{ID: 5, GenrePrincipal: "Comédie"},
	}
	if got := ids(MemeEsprit(films, parrain, 1)); !slices.Equal(got, []uint{3}) {
		t.Errorf("films = %v, attendu [3] : mêmes genres avant un thème rare", got)
	}
}

func TestMemeEsprit_NombreDePointsCommuns(t *testing.T) {
	film := models.Film{ID: 1, GenrePrincipal: "Drame", Themes: []string{"boxe", "deuil", "amitié"}}
	films := []models.Film{
		film,
		{ID: 2, GenrePrincipal: "Drame", Themes: []string{"boxe"}}, // un seul thème, mais rare
		{ID: 3, GenrePrincipal: "Drame", Themes: []string{"deuil", "amitié"}},
		{ID: 4, GenrePrincipal: "Drame"}, // "Drame" seul ne suffit pas
		{ID: 5, GenrePrincipal: "Comédie", Themes: []string{"deuil", "amitié"}},
		{ID: 6, GenrePrincipal: "Comédie", Themes: []string{"deuil", "amitié"}},
	}
	if got, want := ids(MemeEsprit(films, film, 10)), []uint{3, 2}; !slices.Equal(got, want) {
		t.Errorf("films = %v, attendu %v", got, want)
	}
}

func TestMemeEsprit_SagaLimitee(t *testing.T) {
	starWars := func(id uint) models.Film {
		return models.Film{ID: id, GenrePrincipal: "Aventure", Themes: []string{"espace", "jedi"}, Saga: "Star Wars"}
	}
	films := []models.Film{
		starWars(1), starWars(2), starWars(3), starWars(4), starWars(5),
		{ID: 6, GenrePrincipal: "Aventure", Themes: []string{"espace"}},
		{ID: 7, GenrePrincipal: "Comédie"},
	}
	cas := map[int][]uint{
		4: {2, 3, 4, 6}, // 3 de la saga au maximum, puis un autre film
		1: {2},
	}
	for max, want := range cas {
		if got := ids(MemeEsprit(films, films[0], max)); !slices.Equal(got, want) {
			t.Errorf("max %d : films = %v, attendu %v", max, got, want)
		}
	}
}

func TestMemeEsprit_TraitPresentPartout(t *testing.T) {
	films := []models.Film{
		{ID: 1, GenrePrincipal: "Science-Fiction", Themes: []string{"dystopia"}},
		{ID: 2, GenrePrincipal: "Science-Fiction", Themes: []string{"dystopia"}},
	}
	if got := MemeEsprit(films, films[0], 4); got != nil {
		t.Errorf("films = %v, attendu aucun : un trait partagé par tous ne rapproche rien", got)
	}
}
