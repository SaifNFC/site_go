package services

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"demo/internal/models"
)

// SearchByTitre garde les films dont le titre contient tous les mots cherchés,
// sans tenir compte des majuscules, des accents ni de la ponctuation.
func SearchByTitre(films []models.Film, recherche string) []models.Film {
	mots := strings.Fields(normaliser(recherche))
	if len(mots) == 0 {
		return nil
	}
	var res []models.Film
	for _, f := range films {
		if contientTous(normaliser(f.Titre), mots) {
			res = append(res, f)
		}
	}
	return res
}

func contientTous(titre string, mots []string) bool {
	for _, m := range mots {
		if !strings.Contains(titre, m) {
			return false
		}
	}
	return true
}

// "·" est supprimé et non remplacé par une espace : WALL·E répond à "walle" et "wall-e".
var ligatures = strings.NewReplacer("œ", "oe", "æ", "ae", "·", "")

func normaliser(s string) string {
	// NFD sépare la lettre de son accent ("é" = "e" + accent), qu'on retire ensuite.
	s = norm.NFD.String(ligatures.Replace(strings.ToLower(s)))
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.Is(unicode.Mn, r):
			return -1
		case unicode.IsLetter(r), unicode.IsDigit(r):
			return r
		default:
			return ' '
		}
	}, s)
}
