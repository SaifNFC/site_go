package views

import (
	"testing"

	"demo/internal/models"
)

func TestCatalogue_Visibles(t *testing.T) {
	films := make([]models.Film, maxApercu+4)
	cas := []struct {
		nom  string
		page Catalogue
		want int
	}{
		{"accueil", Catalogue{}, maxApercu},
		{"genre choisi", Catalogue{Genre: "Drame"}, len(films)},
		{"recherche", Catalogue{Recherche: "blade"}, len(films)},
		{"décennie", Catalogue{ParDecennie: true}, len(films)},
		{"réalisateur", Catalogue{Realisateur: "David Lynch"}, len(films)},
	}
	for _, c := range cas {
		if got := len(c.page.visibles(films)); got != c.want {
			t.Errorf("%s : %d films, attendu %d", c.nom, got, c.want)
		}
	}
	if got := len(Catalogue{}.visibles(films[:2])); got != 2 {
		t.Errorf("genre peu fourni : %d films, attendu 2", got)
	}
}

func TestDureeEtNote(t *testing.T) {
	for minutes, want := range map[int]string{45: "45 min", 120: "2 h", 125: "2 h 05", 139: "2 h 19"} {
		if got := duree(minutes); got != want {
			t.Errorf("duree(%d) = %q, attendu %q", minutes, got, want)
		}
	}
	for n, want := range map[float64]string{8.438: "8,4", 7: "7,0"} {
		if got := note(n); got != want {
			t.Errorf("note(%v) = %q, attendu %q", n, got, want)
		}
	}
}

func TestRealisateurURL(t *testing.T) {
	if got, want := string(realisateurURL("René Laloux")), "/?realisateur=Ren%C3%A9+Laloux"; got != want {
		t.Errorf("url = %q, attendu %q", got, want)
	}
}
