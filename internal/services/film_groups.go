package services

import (
	"fmt"
	"math/rand/v2"
	"slices"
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

// GenreCount est le nombre de films d'un genre, principal ou secondaire.
type GenreCount struct {
	Nom   string
	Total int
}

// CountGenres compte chaque film dans tous ses genres, du genre le plus fourni au
// moins fourni. "Genre inconnu" est placé à la fin.
func CountGenres(films []models.Film) []GenreCount {
	totaux := make(map[string]int)
	for _, f := range films {
		if f.GenrePrincipal == "" {
			totaux[genreInconnu]++
		}
		for _, g := range f.Genres() {
			totaux[g]++
		}
	}
	res := make([]GenreCount, 0, len(totaux))
	for nom, total := range totaux {
		res = append(res, GenreCount{Nom: nom, Total: total})
	}
	sort.Slice(res, func(i, j int) bool {
		a, b := res[i], res[j]
		if (a.Nom == genreInconnu) != (b.Nom == genreInconnu) {
			return b.Nom == genreInconnu
		}
		if a.Total != b.Total {
			return a.Total > b.Total
		}
		return a.Nom < b.Nom
	})
	return res
}

// FilterByGenre garde les films du genre donné ("Genre inconnu" compris) : d'abord
// ceux dont c'est le genre principal, puis ceux dont c'est un genre secondaire.
func FilterByGenre(films []models.Film, genre string) []models.Film {
	var principal, secondaire []models.Film
	for _, f := range films {
		if libelleGenre(f) == genre {
			principal = append(principal, f)
		} else if slices.Contains(f.GenresSecondaires, genre) {
			secondaire = append(secondaire, f)
		}
	}
	return append(principal, secondaire...)
}

func libelleGenre(f models.Film) string {
	if f.GenrePrincipal == "" {
		return genreInconnu
	}
	return f.GenrePrincipal
}

// GroupByDecennie regroupe par décennie. Groupes et films sont dans l'ordre
// chronologique, les films sans année à la fin.
func GroupByDecennie(films []models.Film) []FilmGroup {
	groupes := groupFilms(films, func(f models.Film) string {
		if f.Annee <= 0 {
			return anneeInconnu
		}
		return fmt.Sprintf("Années %d", f.Annee/10*10)
	})
	for _, g := range groupes {
		sort.SliceStable(g.Films, func(i, j int) bool { return g.Films[i].Annee < g.Films[j].Annee })
	}
	sort.SliceStable(groupes, func(i, j int) bool {
		a, b := groupes[i].Films[0].Annee, groupes[j].Films[0].Annee
		if (a <= 0) != (b <= 0) {
			return b <= 0
		}
		return a < b
	})
	return groupes
}

// Melanger met les films de chaque groupe dans un ordre aléatoire, différent à chaque appel.
func Melanger(groupes []FilmGroup) {
	for _, g := range groupes {
		rand.Shuffle(len(g.Films), func(i, j int) { g.Films[i], g.Films[j] = g.Films[j], g.Films[i] })
	}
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

// FilterByRealisateur garde les films réalisés ou coréalisés par nom.
func FilterByRealisateur(films []models.Film, nom string) []models.Film {
	var res []models.Film
	for _, f := range films {
		if slices.Contains(f.Realisateurs, nom) {
			res = append(res, f)
		}
	}
	return res
}
