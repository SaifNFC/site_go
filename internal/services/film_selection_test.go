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

func TestMemeEsprit_Saga(t *testing.T) {
	starWars := func(id uint) models.Film {
		return models.Film{ID: id, GenrePrincipal: "Aventure", Themes: []string{"espace", "jedi"}, Saga: "Star Wars - Saga"}
	}
	dune := models.Film{ID: 6, GenrePrincipal: "Aventure", Themes: []string{"espace", "jedi"}}
	films := []models.Film{
		starWars(1), starWars(2), starWars(3), starWars(4),
		{ID: 5, TMDBID: 330459, GenrePrincipal: "Aventure", Themes: []string{"espace", "jedi"}}, // Rogue One, saga corrigée
		dune,
		{ID: 7, GenrePrincipal: "Aventure", Themes: []string{"espace"}},
		{ID: 8, GenrePrincipal: "Comédie"},
	}

	if got, want := ids(MemeSaga(films, films[0])), []uint{2, 3, 4, 5}; !slices.Equal(got, want) {
		t.Errorf("même saga = %v, attendu %v", got, want)
	}
	if got := MemeSaga(films, dune); got != nil {
		t.Errorf("film sans saga : %v, attendu aucun", got)
	}
	if got, want := ids(MemeEsprit(films, films[0], 4)), []uint{6, 7}; !slices.Equal(got, want) {
		t.Errorf("sa propre saga est exclue : films = %v, attendu %v", got, want)
	}
	if got, want := ids(MemeEsprit(films, dune, 4)), []uint{1, 2, 3, 7}; !slices.Equal(got, want) {
		t.Errorf("3 films d'une autre saga au maximum : films = %v, attendu %v", got, want)
	}
	if got, want := ids(MemeEsprit(films, dune, 1)), []uint{1}; !slices.Equal(got, want) {
		t.Errorf("une seule place : films = %v, attendu %v", got, want)
	}
}

func TestMemeEsprit_CompleteParPays(t *testing.T) {
	brice := models.Film{ID: 1, Annee: 2005, GenrePrincipal: "Comédie", Themes: []string{"surf"}, Pays: []string{"FR"}}
	films := []models.Film{
		brice,
		{ID: 2, Annee: 2004, GenrePrincipal: "Comédie", GenresSecondaires: []string{"Action"}, Pays: []string{"FR"}},
		{ID: 3, Annee: 1982, GenrePrincipal: "Comédie", Pays: []string{"FR"}},       // mêmes genres, mais plus ancien
		{ID: 4, Annee: 2001, GenrePrincipal: "Comédie", Pays: []string{"CA", "FR"}}, // coproduction
		{ID: 5, Annee: 2005, GenrePrincipal: "Comédie", Pays: []string{"US"}},
		{ID: 6, Annee: 2005, GenrePrincipal: "Drame", Pays: []string{"FR"}},
		{ID: 7, Annee: 1990, GenrePrincipal: "Comédie", Themes: []string{"surf"}, Pays: []string{"FR"}}, // déjà proposé par ses thèmes
	}
	if got, want := ids(MemeEsprit(films, brice, 10)), []uint{7, 4, 3, 2}; !slices.Equal(got, want) {
		t.Errorf("films = %v, attendu %v", got, want)
	}
	if got, want := ids(MemeEsprit(films, brice, 1)), []uint{7}; !slices.Equal(got, want) {
		t.Errorf("sans place libre : films = %v, attendu %v", got, want)
	}
}

func TestMemeSaga_HobbitEtSeigneurDesAnneaux(t *testing.T) {
	films := []models.Film{
		{ID: 1, TMDBID: 120, Saga: "Le Seigneur des anneaux - Saga"},
		{ID: 2, TMDBID: 49051, Saga: "Le Hobbit - Saga"},
		{ID: 3, TMDBID: 57158, Saga: "Le Hobbit - Saga"},
		{ID: 4, TMDBID: 122917, Saga: "Le Hobbit - Saga"},
		{ID: 5, TMDBID: 671, Saga: "Harry Potter - Saga"},
	}
	if got, want := ids(MemeSaga(films, films[0])), []uint{2, 3, 4}; !slices.Equal(got, want) {
		t.Errorf("depuis Le Seigneur des anneaux : films = %v, attendu %v", got, want)
	}
	if got, want := ids(MemeSaga(films, films[1])), []uint{1, 3, 4}; !slices.Equal(got, want) {
		t.Errorf("depuis Le Hobbit : films = %v, attendu %v", got, want)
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

func TestMemeEsprit_BiopicNeComptePas(t *testing.T) {
	film := models.Film{ID: 1, GenrePrincipal: "Biopic", GenresSecondaires: []string{"Crime"}, Themes: []string{"fraude"}}
	films := []models.Film{
		film,
		{ID: 2, GenrePrincipal: "Biopic", Themes: []string{"fraude"}}, // Biopic est leur seul genre commun
		{ID: 3, GenrePrincipal: "Crime", Themes: []string{"fraude"}},
		{ID: 4, GenrePrincipal: "Comédie"},
	}
	if got, want := ids(MemeEsprit(films, film, 4)), []uint{3}; !slices.Equal(got, want) {
		t.Errorf("films = %v, attendu %v", got, want)
	}
	if film.GenrePrincipal != "Biopic" || film.GenresSecondaires[0] != "Crime" {
		t.Errorf("film modifié : %v", film.Genres())
	}
}

func TestMemeEsprit_Pays(t *testing.T) {
	film := models.Film{ID: 1, GenrePrincipal: "Comédie", Themes: []string{"noël"}, Pays: []string{"FR"}}
	films := []models.Film{
		film,
		{ID: 2, GenrePrincipal: "Comédie", Themes: []string{"noël"}, Pays: []string{"US"}},
		{ID: 3, GenrePrincipal: "Comédie", Themes: []string{"noël"}, Pays: []string{"FR"}},
		{ID: 4, GenrePrincipal: "Drame", Pays: []string{"US"}},
	}
	if got, want := ids(MemeEsprit(films, film, 2)), []uint{3, 2}; !slices.Equal(got, want) {
		t.Errorf("comédie : films = %v, attendu %v", got, want)
	}
	// Le pays ne compte pas pour un western : l'ID départage.
	for i := range films[:3] {
		films[i].GenrePrincipal = "Western"
	}
	if got, want := ids(MemeEsprit(films, films[0], 2)), []uint{2, 3}; !slices.Equal(got, want) {
		t.Errorf("western : films = %v, attendu %v", got, want)
	}
}

func TestMemeEsprit_Epoque(t *testing.T) {
	film := models.Film{ID: 1, GenrePrincipal: "Guerre", Themes: []string{"tranchée"}, Annee: 1995}
	films := []models.Film{
		film,
		{ID: 2, GenrePrincipal: "Guerre", Themes: []string{"tranchée"}, Annee: 1957},
		{ID: 3, GenrePrincipal: "Guerre", Themes: []string{"tranchée"}, Annee: 1998},
		{ID: 4, GenrePrincipal: "Drame", Annee: 1995},
	}
	if got, want := ids(MemeEsprit(films, film, 2)), []uint{3, 2}; !slices.Equal(got, want) {
		t.Errorf("films = %v, attendu %v", got, want)
	}
}

func TestMemeRealisateur(t *testing.T) {
	lana, lilly := "Lana Wachowski", "Lilly Wachowski"
	films := []models.Film{
		{ID: 1, GenrePrincipal: "Action", Themes: []string{"dystopie"}, Saga: "Matrix", Realisateurs: []string{lana, lilly}, NoteTMDB: 8.2},
		{ID: 2, GenrePrincipal: "Action", Themes: []string{"dystopie"}, Saga: "Matrix", Realisateurs: []string{lana, lilly}, NoteTMDB: 7},
		{ID: 3, GenrePrincipal: "Action", Themes: []string{"dystopie"}, Realisateurs: []string{lana}, NoteTMDB: 6.9},
		{ID: 4, GenrePrincipal: "Action", Themes: []string{"dystopie"}, Realisateurs: []string{lilly, "Tom Tykwer"}, NoteTMDB: 7.5},
		{ID: 5, GenrePrincipal: "Action", Themes: []string{"dystopie"}, Realisateurs: []string{"Ridley Scott"}, NoteTMDB: 9},
		{ID: 6, GenrePrincipal: "Drame"},
		{ID: 7, GenrePrincipal: "Drame"},
	}
	// Les mieux notés d'abord, sans la saga.
	if got, want := ids(MemeRealisateur(films, films[0], 10)), []uint{4, 3}; !slices.Equal(got, want) {
		t.Errorf("même réalisateur = %v, attendu %v", got, want)
	}
	if got, want := ids(MemeRealisateur(films, films[0], 1)), []uint{4}; !slices.Equal(got, want) {
		t.Errorf("même réalisateur, max 1 = %v, attendu %v", got, want)
	}
	// Deux films sans réalisateur connu ne sont pas du même.
	if got := MemeRealisateur(films, films[5], 10); len(got) != 0 {
		t.Errorf("réalisateur inconnu = %v, attendu aucun", ids(got))
	}
	// Le film 4, déjà affiché, n'est pas suggéré ; le 3, du même réalisateur, peut l'être.
	if got, want := ids(MemeEsprit(films, films[0], 10, films[3])), []uint{3, 5}; !slices.Equal(got, want) {
		t.Errorf("même esprit = %v, attendu %v", got, want)
	}
}

func TestMemeSaga_PrometheusEtAlien(t *testing.T) {
	films := []models.Film{
		{ID: 1, TMDBID: 348, Saga: "Alien"},
		{ID: 2, TMDBID: 679, Saga: "Alien"},
		{ID: 3, TMDBID: 70981, Saga: "Prometheus"},
	}
	if got, want := ids(MemeSaga(films, films[2])), []uint{1, 2}; !slices.Equal(got, want) {
		t.Errorf("films = %v, attendu %v", got, want)
	}
}
