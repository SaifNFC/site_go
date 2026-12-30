package services

import (
	"reflect"
	"testing"

	"demo/internal/models"
)

func TestSearchByTitre(t *testing.T) {
	films := []models.Film{
		{Titre: "Le Fabuleux Destin d'Amélie Poulain"},
		{Titre: "WALL·E"},
		{Titre: "Blade Runner"},
		{Titre: "Blade Runner 2049"},
	}
	cas := map[string][]string{
		"AMELIE":      {"Le Fabuleux Destin d'Amélie Poulain"},
		"wall-e":      {"WALL·E"},
		"walle":       {"WALL·E"},
		"runner":      {"Blade Runner", "Blade Runner 2049"},
		"2049 blade":  {"Blade Runner 2049"},
		"introuvable": nil,
		"  ?! ":       nil,
	}
	for recherche, want := range cas {
		var got []string
		for _, f := range SearchByTitre(films, recherche) {
			got = append(got, f.Titre)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("recherche %q = %v, attendu %v", recherche, got, want)
		}
	}
}
