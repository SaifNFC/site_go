package tmdb

import (
	"errors"
	"net/http"
	"os"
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

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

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
