package services

import (
	"slices"
	"testing"

	"demo/internal/tmdb"
)

func TestCorrigerGenre(t *testing.T) {
	cas := []struct {
		nom          string
		id           int
		genres, want []string
	}{
		{"Joker", 475557, []string{"Crime", "Thriller", "Drame"}, []string{"Drame", "Crime", "Thriller"}},
		{"déjà en tête", 68, []string{"Science-Fiction", "Comédie"}, []string{"Science-Fiction", "Comédie"}},
		{"genre absent chez TMDB", 872585, []string{"Drame", "Guerre"}, []string{"Biopic", "Drame", "Guerre"}},
		{"comédie musicale garde Romance", 313369, []string{"Comédie", "Drame", "Romance"}, []string{"Comédie musicale", "Romance", "Comédie"}},
		{"animation en premier", 10020, []string{"Romance", "Familial", "Animation", "Fantastique"}, []string{"Animation", "Romance", "Familial"}},
		{"animation pour adultes", 149, []string{"Animation", "Science-Fiction", "Action"}, []string{"Science-Fiction", "Animation", "Action"}},
		{"film non corrigé", 1, []string{"Action", "Science-Fiction"}, []string{"Action", "Science-Fiction"}},
	}
	for _, c := range cas {
		m := &tmdb.Movie{ID: c.id}
		for _, g := range c.genres {
			m.Genres = append(m.Genres, tmdb.Genre{Name: g})
		}
		corrigerGenre(m)
		if got := append([]string{m.GenrePrincipal()}, m.GenresSecondaires()...); !slices.Equal(got, c.want) {
			t.Errorf("%s : genres = %v, attendu %v", c.nom, got, c.want)
		}
	}
}

func TestCorrigerTitre(t *testing.T) {
	cas := []struct {
		id            int
		titre, attend string
	}{
		{81, "Le Vaisseau fantôme", "Nausicaä de la vallée du vent"},
		{603, "Matrix", "Matrix"},
	}
	for _, c := range cas {
		m := &tmdb.Movie{ID: c.id, Title: c.titre}
		corrigerTitre(m)
		if m.Title != c.attend {
			t.Errorf("film %d : titre = %q, attendu %q", c.id, m.Title, c.attend)
		}
	}
}

func TestMasquerGenres(t *testing.T) {
	cas := []struct {
		nom                         string
		genres, wantGenres, wantThs []string
	}{
		{"thème caché", []string{"Romance", "Familial", "Animation"}, []string{"Romance", "Animation"}, []string{"Familial"}},
		{"deux genres masqués", []string{"Histoire", "Drame", "Familial"}, []string{"Drame"}, []string{"Familial", "Histoire"}},
		{"seul genre", []string{"Familial"}, []string{"Familial"}, nil},
		{"pas familial", []string{"Action"}, []string{"Action"}, nil},
	}
	for _, c := range cas {
		m := &tmdb.Movie{}
		for _, g := range c.genres {
			m.Genres = append(m.Genres, tmdb.Genre{Name: g})
		}
		masquerGenres(m)
		if got := append([]string{m.GenrePrincipal()}, m.GenresSecondaires()...); !slices.Equal(got, c.wantGenres) {
			t.Errorf("%s : genres = %v, attendu %v", c.nom, got, c.wantGenres)
		}
		if got := m.Themes(); !slices.Equal(got, c.wantThs) {
			t.Errorf("%s : thèmes = %v, attendu %v", c.nom, got, c.wantThs)
		}
	}
}

func TestCorrigerGenre_MagicienDOz(t *testing.T) {
	m := &tmdb.Movie{ID: 630, Genres: []tmdb.Genre{{Name: "Aventure"}, {Name: "Fantastique"}}}
	corrigerGenre(m)
	if got := m.GenrePrincipal(); got != "Fantastique" {
		t.Errorf("principal = %q, attendu Fantastique", got)
	}
	if got, want := m.GenresSecondaires(), []string{"Comédie musicale", "Aventure"}; !slices.Equal(got, want) {
		t.Errorf("secondaires = %v, attendu %v", got, want)
	}
}

func TestCorrigerGenre_TopGunSansRomance(t *testing.T) {
	m := &tmdb.Movie{ID: 744, Genres: []tmdb.Genre{{Name: "Action"}, {Name: "Drame"}, {Name: "Romance"}}}
	corrigerGenre(m)
	if got, want := m.GenresSecondaires(), []string{"Drame"}; m.GenrePrincipal() != "Action" || !slices.Equal(got, want) {
		t.Errorf("genres = %v, attendu Action et Drame", m.Genres)
	}
}
