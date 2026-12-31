package services

import (
	"reflect"
	"slices"
	"testing"

	"demo/internal/models"
)

func resume(groupes []FilmGroup) map[string][]string {
	res := make(map[string][]string)
	for _, g := range groupes {
		for _, f := range g.Films {
			res[g.Titre] = append(res[g.Titre], f.Titre)
		}
	}
	return res
}

func titres(groupes []FilmGroup) []string {
	var res []string
	for _, g := range groupes {
		res = append(res, g.Titre)
	}
	return res
}

func TestGroupByGenre(t *testing.T) {
	groupes := GroupByGenre([]models.Film{
		{Titre: "A"},
		{Titre: "B"},
		{Titre: "C", GenrePrincipal: "Horreur"},
		{Titre: "D", GenrePrincipal: "Drame"},
		{Titre: "E", GenrePrincipal: "Science-Fiction"},
		{Titre: "F", GenrePrincipal: "Science-Fiction"},
	})

	if got, want := titres(groupes), []string{"Science-Fiction", "Drame", "Horreur", genreInconnu}; !reflect.DeepEqual(got, want) {
		t.Errorf("ordre des groupes = %v, attendu %v", got, want)
	}
	if got, want := resume(groupes)["Science-Fiction"], []string{"E", "F"}; !reflect.DeepEqual(got, want) {
		t.Errorf("films = %v, attendu %v", got, want)
	}
}

func TestFilterByGenre(t *testing.T) {
	films := []models.Film{
		{Titre: "Alien", GenrePrincipal: "Horreur"},
		{Titre: "Matrix", GenrePrincipal: "Action", GenresSecondaires: []string{"Science-Fiction", "Horreur"}},
		{Titre: "Sans genre"},
		{Titre: "La Mouche", GenrePrincipal: "Horreur"},
	}

	cas := map[string][]string{
		"Horreur":    {"Alien", "La Mouche", "Matrix"}, // principal d'abord
		genreInconnu: {"Sans genre"},
		"Western":    nil,
	}
	for genre, want := range cas {
		var got []string
		for _, f := range FilterByGenre(films, genre) {
			got = append(got, f.Titre)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("FilterByGenre(%q) = %v, attendu %v", genre, got, want)
		}
	}
}

func TestCountGenres(t *testing.T) {
	got := CountGenres([]models.Film{
		{Titre: "Sans genre 1"},
		{Titre: "Sans genre 2"},
		{Titre: "Sans genre 3"},
		{GenrePrincipal: "Action", GenresSecondaires: []string{"Science-Fiction"}},
		{GenrePrincipal: "Science-Fiction", GenresSecondaires: []string{"Drame"}},
	})
	want := []GenreCount{{"Science-Fiction", 2}, {"Action", 1}, {"Drame", 1}, {genreInconnu, 3}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("genres = %v, attendu %v", got, want)
	}
}

func TestGroupByDecennie(t *testing.T) {
	groupes := GroupByDecennie([]models.Film{
		{Titre: "Sans année"},
		{Titre: "Matrix", Annee: 1999},
		{Titre: "Akira", Annee: 1988},
		{Titre: "Total Recall", Annee: 1990},
	})

	if got, want := titres(groupes), []string{"Années 1980", "Années 1990", anneeInconnu}; !reflect.DeepEqual(got, want) {
		t.Errorf("ordre des groupes = %v, attendu %v", got, want)
	}
	if got, want := resume(groupes)["Années 1990"], []string{"Total Recall", "Matrix"}; !reflect.DeepEqual(got, want) {
		t.Errorf("films = %v, attendu %v", got, want)
	}
}

func TestGroupFilms_Vide(t *testing.T) {
	if g := GroupByGenre(nil); len(g) != 0 {
		t.Errorf("groupes = %v, attendu aucun", g)
	}
	if g := GroupByDecennie(nil); len(g) != 0 {
		t.Errorf("groupes = %v, attendu aucun", g)
	}
}

func TestMelanger(t *testing.T) {
	var films []models.Film
	for id := uint(1); id <= 50; id++ {
		films = append(films, models.Film{ID: id, GenrePrincipal: "Drame"})
	}
	groupes := GroupByGenre(films)
	Melanger(groupes)

	melange := ids(groupes[0].Films)
	if reflect.DeepEqual(melange, ids(films)) {
		t.Error("ordre inchangé après le mélange")
	}
	if films[0].ID != 1 || films[49].ID != 50 {
		t.Error("la liste de départ a été modifiée")
	}
	vus := make(map[uint]bool)
	for _, id := range melange {
		vus[id] = true
	}
	if len(melange) != 50 || len(vus) != 50 {
		t.Errorf("%d films dont %d différents, attendu 50", len(melange), len(vus))
	}
}

func TestFilterByRealisateur(t *testing.T) {
	films := []models.Film{
		{ID: 1, Realisateurs: []string{"Lana Wachowski", "Lilly Wachowski"}},
		{ID: 2, Realisateurs: []string{"David Lynch"}},
		{ID: 3},
		{ID: 4, Realisateurs: []string{"Lana Wachowski", "Lilly Wachowski", "Tom Tykwer"}},
	}
	if got, want := ids(FilterByRealisateur(films, "Lilly Wachowski")), []uint{1, 4}; !slices.Equal(got, want) {
		t.Errorf("films = %v, attendu %v", got, want)
	}
	if got := FilterByRealisateur(films, "Inconnu"); len(got) != 0 {
		t.Errorf("films = %v, attendu aucun", got)
	}
}
