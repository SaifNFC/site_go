package services

import (
	"fmt"
	"sort"

	"demo/internal/models"
)

const (
	genreInconnu = "Genre inconnu"
	anneeInconnu = "Année inconnue"
)

// FilmGroup est une section du catalogue (un genre ou une décennie).
type FilmGroup struct {
	Titre string
	Films []models.Film
}

// GroupByGenre regroupe par genre principal, du genre le plus fourni au moins
// fourni. Les films sans genre sont placés à la fin.
func GroupByGenre(films []models.Film) []FilmGroup {
	groupes := groupFilms(films, libelleGenre)
	sort.SliceStable(groupes, func(i, j int) bool {
		a, b := groupes[i], groupes[j]
		if (a.Titre == genreInconnu) != (b.Titre == genreInconnu) {
			return b.Titre == genreInconnu
		}
		if len(a.Films) != len(b.Films) {
			return len(a.Films) > len(b.Films)
		}
		return a.Titre < b.Titre
	})
	return groupes
}

// FilterByGenre ne garde que les films du genre donné, tel qu'affiché par
// GroupByGenre ("Genre inconnu" compris).
func FilterByGenre(films []models.Film, genre string) []models.Film {
	var res []models.Film
	for _, f := range films {
		if libelleGenre(f) == genre {
			res = append(res, f)
		}
	}
	return res
}

func libelleGenre(f models.Film) string {
	if f.GenrePrincipal == "" {
		return genreInconnu
	}
	return f.GenrePrincipal
}

// GroupByDecennie regroupe par décennie, dans l'ordre chronologique. Les films
// sans année sont placés à la fin.
func GroupByDecennie(films []models.Film) []FilmGroup {
	groupes := groupFilms(films, func(f models.Film) string {
		if f.Annee <= 0 {
			return anneeInconnu
		}
		return fmt.Sprintf("Années %d", f.Annee/10*10)
	})
	sort.SliceStable(groupes, func(i, j int) bool {
		a, b := groupes[i].Films[0].Annee, groupes[j].Films[0].Annee
		if (a <= 0) != (b <= 0) {
			return b <= 0
		}
		return a < b
	})
	return groupes
}

// groupFilms conserve l'ordre des films reçus à l'intérieur de chaque groupe.
func groupFilms(films []models.Film, cle func(models.Film) string) []FilmGroup {
	index := make(map[string]int)
	var groupes []FilmGroup
	for _, f := range films {
		k := cle(f)
		i, ok := index[k]
		if !ok {
			i = len(groupes)
			index[k] = i
			groupes = append(groupes, FilmGroup{Titre: k})
		}
		groupes[i].Films = append(groupes[i].Films, f)
	}
	return groupes
}
