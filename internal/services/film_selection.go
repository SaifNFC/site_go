package services

import (
	"cmp"
	"math"
	"slices"
	"time"

	"demo/internal/models"
)

// SeanceDuJour choisit le film mis en avant : le même toute la journée, sans
// rien stocker en base. Renvoie nil si le catalogue est vide.
func SeanceDuJour(films []models.Film, jour time.Time) *models.Film {
	if len(films) == 0 {
		return nil
	}
	return &films[jour.YearDay()%len(films)]
}

// themesIgnores liste les mots-clés TMDB qui décrivent un ton ou une origine, pas un
// sujet : ils rapprocheraient des films sans rapport. Filtrés ici plutôt qu'à la sync,
// pour pouvoir changer la liste sans resynchroniser.
var themesIgnores = map[string]bool{
	"audacious":              true,
	"based on novel or book": true,
	"commanding":             true,
	"critical":               true,
	"excited":                true,
	"halloween":              true,
	"hilarious":              true,
	"inspirational":          true,
	"intense":                true,
	"mysterious":             true,
	"remake":                 true,
	"suspenseful":            true,
	"symbolism":              true,
}

// genresCompares renvoie les genres utiles aux suggestions. Biopic n'en fait pas partie :
// deux vies réelles peuvent n'avoir rien d'autre en commun.
func genresCompares(f models.Film) []string {
	return slices.DeleteFunc(f.Genres(), func(g string) bool { return g == genreBiopic })
}

// trait est un genre ou un thème, distingués pour ne pas confondre deux homonymes.
type trait struct {
	theme bool
	nom   string
}

func traits(f models.Film) map[trait]bool {
	res := make(map[trait]bool)
	for _, g := range genresCompares(f) {
		res[trait{nom: g}] = true
	}
	for _, t := range f.Themes {
		if !themesIgnores[t] {
			res[trait{theme: true, nom: t}] = true
		}
	}
	return res
}

// sagasCorrigees complète ou remplace la saga de TMDB, par identifiant TMDB.
var sagasCorrigees = map[int]string{
	330459: "Star Wars - Saga", // Rogue One : dans aucune saga chez TMDB
	// Le Hobbit : saga séparée chez TMDB, réunie ici avec Le Seigneur des anneaux.
	49051:  "Le Seigneur des anneaux - Saga",
	57158:  "Le Seigneur des anneaux - Saga",
	122917: "Le Seigneur des anneaux - Saga",
	// Prometheus : préquelle hors de la saga Alien chez TMDB.
	348:   "Alien - Saga",
	679:   "Alien - Saga",
	70981: "Alien - Saga",
}

func saga(f models.Film) string {
	if s, ok := sagasCorrigees[f.TMDBID]; ok {
		return s
	}
	return f.Saga
}

// MemeSaga renvoie les autres films de la saga de film, dans l'ordre de films.
func MemeSaga(films []models.Film, film models.Film) []models.Film {
	var res []models.Film
	for _, f := range films {
		if f.ID != film.ID && saga(film) != "" && saga(f) == saga(film) {
			res = append(res, f)
		}
	}
	return res
}

// MemeRealisateur renvoie jusqu'à max autres films des réalisateurs de film, les mieux
// notés d'abord, sans ceux de sa saga, déjà affichés par MemeSaga.
func MemeRealisateur(films []models.Film, film models.Film, max int) []models.Film {
	var res []models.Film
	for _, f := range films {
		memeSaga := saga(film) != "" && saga(f) == saga(film)
		if f.ID != film.ID && !memeSaga && enCommun(film.Realisateurs, f.Realisateurs) {
			res = append(res, f)
		}
	}
	slices.SortStableFunc(res, func(a, b models.Film) int {
		return cmp.Compare(b.NoteTMDB, a.NoteTMDB)
	})
	return res[:min(max, len(res))]
}

// minCommuns évite de rapprocher deux films sur un seul genre répandu, comme "Drame".
const minCommuns = 2

// MemeEsprit renvoie jusqu'à max films proches de film, du plus proche au moins proche.
//
// Chaque genre ou thème partagé rapporte log(nb de films / nb de films qui l'ont) :
// un trait rare rapproche beaucoup, un trait présent partout ne compte pas. Les films
// sans point commun utile ne sont pas proposés.
//
// Le total est multiplié par le nombre de points communs (minCommuns au moins), puis
// par proximiteGenres : un thème rare suffirait sinon à rapprocher Le Parrain
// d'Edward aux mains d'argent. S'ajoutent le pays (poidsPays) et l'époque
// (proximiteEpoque).
//
// Les films de dejaAffiches, montrés ailleurs sur la fiche, ne sont pas proposés.
func MemeEsprit(films []models.Film, film models.Film, max int, dejaAffiches ...models.Film) []models.Film {
	frequence := make(map[trait]int)
	traitsParFilm := make([]map[trait]bool, len(films))
	for i, f := range films {
		traitsParFilm[i] = traits(f)
		for t := range traitsParFilm[i] {
			frequence[t]++
		}
	}

	frequencePays := make(map[string]int)
	for _, f := range films {
		for _, p := range f.Pays {
			frequencePays[p]++
		}
	}

	type candidat struct {
		film  models.Film
		score float64
	}
	var candidats []candidat
	reference := traits(film)
	for i, f := range films {
		proximite := proximiteGenres(genresCompares(film), genresCompares(f))
		if f.ID == film.ID || proximite == 0 {
			continue
		}
		score, communs := 0.0, 0
		for t := range traitsParFilm[i] {
			if reference[t] {
				score += math.Log(float64(len(films)) / float64(frequence[t]))
				communs++
			}
		}
		score += poidsPays(frequencePays, len(films), film, f)
		score *= proximite * float64(communs) * proximiteEpoque(film, f)
		if communs >= minCommuns && score > 0 {
			candidats = append(candidats, candidat{f, score})
		}
	}
	// L'ID départage les égalités (et les arrondis) : même ordre à chaque affichage.
	slices.SortFunc(candidats, func(a, b candidat) int {
		if math.Abs(a.score-b.score) > 1e-9 {
			return cmp.Compare(b.score, a.score)
		}
		return cmp.Compare(a.film.ID, b.film.ID)
	})

	var res []models.Film
	parSaga := make(map[string]int)
	ajouter := func(f models.Film) {
		memeID := func(r models.Film) bool { return r.ID == f.ID }
		if len(res) == max || slices.ContainsFunc(res, memeID) || slices.ContainsFunc(dejaAffiches, memeID) {
			return
		}
		s := saga(f)
		if s != "" && s == saga(film) {
			return // déjà affiché par MemeSaga
		}
		// Une autre saga ne prend jamais toutes les places : Dune ne proposerait que Star Wars.
		if s != "" {
			if max > 1 && parSaga[s] == max-1 {
				return
			}
			parSaga[s]++
		}
		res = append(res, f)
	}
	for _, c := range candidats {
		ajouter(c.film)
	}
	if len(res) < max {
		for _, f := range memePays(films, film) {
			ajouter(f)
		}
	}
	return res
}

// genresPays liste les genres où le pays compte : l'humour, le polar et l'animation ont
// un style propre à chaque pays.
var genresPays = []string{genreAnimation, "Comédie", genrePolar}

// poidsPays rapporte autant qu'un thème de même rareté si les deux films ont en commun un
// pays et un genre de genresPays : partager la France rapproche beaucoup, partager les
// États-Unis presque pas.
func poidsPays(frequence map[string]int, total int, film, autre models.Film) float64 {
	if !slices.ContainsFunc(genresPays, func(g string) bool {
		return slices.Contains(film.Genres(), g) && slices.Contains(autre.Genres(), g)
	}) {
		return 0
	}
	poids := 0.0
	for _, p := range film.Pays {
		if slices.Contains(autre.Pays, p) {
			poids = max(poids, math.Log(float64(total)/float64(frequence[p])))
		}
	}
	return poids
}

// proximiteEpoque va de 1 (même année) à 0,6 (30 ans d'écart ou plus) : un vieux film très
// proche peut encore être proposé.
func proximiteEpoque(film, autre models.Film) float64 {
	if film.Annee == 0 || autre.Annee == 0 {
		return 1
	}
	ecart := min(max(film.Annee-autre.Annee, autre.Annee-film.Annee), 30)
	return 1 - 0.4*float64(ecart)/30
}

// memePays renvoie les films d'un même pays et d'un même genre que film : genres les plus
// proches d'abord, puis années les plus proches. Complète les fiches qui ont trop peu de
// thèmes, comme Brice de Nice.
func memePays(films []models.Film, film models.Film) []models.Film {
	var res []models.Film
	for _, f := range films {
		if f.ID != film.ID && enCommun(film.Pays, f.Pays) && enCommun(genresCompares(film), genresCompares(f)) {
			res = append(res, f)
		}
	}
	ecart := func(f models.Film) int { return max(f.Annee-film.Annee, film.Annee-f.Annee) }
	slices.SortStableFunc(res, func(a, b models.Film) int {
		return cmp.Or(
			cmp.Compare(proximiteGenres(genresCompares(film), genresCompares(b)), proximiteGenres(genresCompares(film), genresCompares(a))),
			cmp.Compare(ecart(a), ecart(b)),
		)
	})
	return res
}

func enCommun(a, b []string) bool {
	return slices.ContainsFunc(a, func(v string) bool { return slices.Contains(b, v) })
}

// proximiteGenres va de 0 (aucun genre commun) à 1 (mêmes genres). Un film sans genre
// n'est comparé que sur ses thèmes.
func proximiteGenres(film, autre []string) float64 {
	if len(film) == 0 {
		return 1
	}
	communs := 0
	for _, g := range film {
		if slices.Contains(autre, g) {
			communs++
		}
	}
	return 2 * float64(communs) / float64(len(film)+len(autre))
}
