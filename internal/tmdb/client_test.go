package tmdb

import (
	"errors"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/joho/godotenv"
)

func TestClient_GetMovie(t *testing.T) {
	_ = godotenv.Load("../../.env")

	apiKey := os.Getenv("TMDB_API_KEY")
	if apiKey == "" {
		t.Skip("TMDB_API_KEY non défini, test ignoré")
	}

	client := NewClient(apiKey)

	movie, err := client.GetMovie(550) // Fight Club
	if err != nil {
		t.Fatalf("GetMovie a échoué: %v", err)
	}

	if movie.ID != 550 {
		t.Errorf("id attendu 550, obtenu %d", movie.ID)
	}
	if movie.Title == "" {
		t.Error("titre vide")
	}
}

func TestClient_GetMovie_NotFound(t *testing.T) {
	_ = godotenv.Load("../../.env")

	apiKey := os.Getenv("TMDB_API_KEY")
	if apiKey == "" {
		t.Skip("TMDB_API_KEY non défini, test ignoré")
	}

	client := NewClient(apiKey)

	_, err := client.GetMovie(0)
	if err != ErrMovieNotFound {
		t.Errorf("erreur attendue ErrMovieNotFound, obtenu %v", err)
	}
}

func TestMovie_Genres(t *testing.T) {
	g := func(noms ...string) *Movie {
		m := &Movie{}
		for _, n := range noms {
			m.Genres = append(m.Genres, Genre{Name: n})
		}
		return m
	}
	cas := []struct {
		movie       *Movie
		principal   string
		secondaires []string
	}{
		{g(), "", nil},
		{g("Drame"), "Drame", nil},
		{g("Action", "Science-Fiction"), "Action", []string{"Science-Fiction"}},
		{g("Action", "Aventure", "Drame", "Horreur"), "Action", []string{"Aventure", "Drame"}},
	}
	for _, c := range cas {
		if got := c.movie.GenrePrincipal(); got != c.principal {
			t.Errorf("principal = %q, attendu %q", got, c.principal)
		}
		if got := c.movie.GenresSecondaires(); !slices.Equal(got, c.secondaires) {
			t.Errorf("secondaires = %v, attendu %v", got, c.secondaires)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestClient_GetMovie_Themes(t *testing.T) {
	client := NewClient("cle")
	client.httpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if got := r.URL.Query().Get("append_to_response"); got != "keywords,credits" {
			t.Errorf("append_to_response = %q, attendu keywords,credits", got)
		}
		corps := `{"id":1,"title":"Matrix","keywords":{"keywords":[{"id":1,"name":"dystopia"},{"id":2,"name":"messiah"}]}}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(corps))}, nil
	})

	movie, err := client.GetMovie(1)
	if err != nil {
		t.Fatalf("GetMovie a échoué: %v", err)
	}
	if got, want := movie.Themes(), []string{"dystopia", "messiah"}; !slices.Equal(got, want) {
		t.Errorf("thèmes = %v, attendu %v", got, want)
	}
}

func TestClient_GetMovie_Saga(t *testing.T) {
	cas := map[string]string{
		`{"id":1,"belongs_to_collection":{"id":10,"name":"Star Wars - Saga"}}`: "Star Wars - Saga",
		`{"id":1,"belongs_to_collection":null}`:                                "",
	}
	for corps, want := range cas {
		client := NewClient("cle")
		client.httpClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(corps))}, nil
		})
		movie, err := client.GetMovie(1)
		if err != nil {
			t.Fatalf("GetMovie a échoué: %v", err)
		}
		if got := movie.Saga(); got != want {
			t.Errorf("saga = %q, attendu %q", got, want)
		}
	}
}

func TestClient_GetMovie_Fiche(t *testing.T) {
	client := NewClient("cle")
	client.httpClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		corps := `{"id":603,"runtime":136,"vote_average":8.2,"credits":{"crew":[
			{"name":"Lana Wachowski","job":"Director"},{"name":"Lana Wachowski","job":"Writer"},
			{"name":"Bill Pope","job":"Director of Photography"},{"name":"Lilly Wachowski","job":"Director"}]}}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(corps))}, nil
	})
	movie, err := client.GetMovie(603)
	if err != nil {
		t.Fatalf("GetMovie a échoué: %v", err)
	}
	if got, want := movie.Realisateurs(), []string{"Lana Wachowski", "Lilly Wachowski"}; !slices.Equal(got, want) {
		t.Errorf("réalisateurs = %v, attendu %v", got, want)
	}
	if movie.Duree != 136 || movie.Note != 8.2 {
		t.Errorf("durée = %d, note = %v, attendu 136 et 8.2", movie.Duree, movie.Note)
	}
}

func TestClient_GetMovie_Pays(t *testing.T) {
	client := NewClient("cle")
	client.httpClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		corps := `{"id":1,"origin_country":["CA","FR"]}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(corps))}, nil
	})
	movie, err := client.GetMovie(1)
	if err != nil {
		t.Fatalf("GetMovie a échoué: %v", err)
	}
	if want := []string{"CA", "FR"}; !slices.Equal(movie.Pays, want) {
		t.Errorf("pays = %v, attendu %v", movie.Pays, want)
	}
}

func TestClient_GetMovie_ErreurReseauSansCleAPI(t *testing.T) {
	const apiKey = "cle-secrete-de-test"
	errReseau := errors.New("connexion refusée")

	client := NewClient(apiKey)
	client.httpClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errReseau
	})

	_, err := client.GetMovie(550)
	if !errors.Is(err, errReseau) {
		t.Fatalf("erreur = %v, la cause d'origine doit être conservée", err)
	}
	if strings.Contains(err.Error(), apiKey) {
		t.Errorf("la clé API apparaît dans l'erreur : %v", err)
	}
}
