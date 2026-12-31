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
