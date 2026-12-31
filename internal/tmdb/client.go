package tmdb

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const (
	baseURL              = "https://api.themoviedb.org/3"
	maxGenresSecondaires = 2
)

var ErrMovieNotFound = errors.New("film introuvable sur tmdb")

type Client struct {
	apiKey     string
	httpClient *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

type Movie struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	ReleaseDate string  `json:"release_date"`
	PosterPath  string  `json:"poster_path"`
	Overview    string  `json:"overview"`
	Genres      []Genre `json:"genres"`
	// Pays contient les codes des pays d'origine, comme "FR".
	Pays []string `json:"origin_country"`
	// Collection est la saga du film, nil s'il n'en fait pas partie.
	Collection *struct {
		Name string `json:"name"`
	} `json:"belongs_to_collection"`
	// Duree est en minutes, 0 si inconnue.
	Duree int `json:"runtime"`
	// Note est la moyenne des votes sur 10, 0 sans vote.
	Note float64 `json:"vote_average"`
	// Keywords et Credits sont remplis grâce à append_to_response.
	Keywords struct {
		Keywords []Keyword `json:"keywords"`
	} `json:"keywords"`
	Credits struct {
		Crew []struct {
			Name string `json:"name"`
			Job  string `json:"job"`
		} `json:"crew"`
	} `json:"credits"`
}

type Keyword struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Genre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// GenrePrincipal renvoie le premier genre listé : TMDB n'en désigne pas de principal.
func (m *Movie) GenrePrincipal() string {
	if len(m.Genres) == 0 {
		return ""
	}
	return m.Genres[0].Name
}

// GenresSecondaires renvoie les genres listés après le principal, 2 au maximum.
func (m *Movie) GenresSecondaires() []string {
	var noms []string
	for i := 1; i < len(m.Genres) && i <= maxGenresSecondaires; i++ {
		noms = append(noms, m.Genres[i].Name)
	}
	return noms
}

// Themes renvoie les mots-clés du film (en anglais, TMDB ne les traduit pas).
func (m *Movie) Themes() []string {
	var noms []string
	for _, k := range m.Keywords.Keywords {
		noms = append(noms, k.Name)
	}
	return noms
}

// Saga renvoie le nom de la saga, vide si le film n'en fait pas partie.
func (m *Movie) Saga() string {
	if m.Collection == nil {
		return ""
	}
	return m.Collection.Name
}

func (m *Movie) Realisateurs() []string {
	var noms []string
	for _, p := range m.Credits.Crew {
		if p.Job == "Director" {
			noms = append(noms, p.Name)
		}
	}
	return noms
}

func (c *Client) GetMovie(tmdbID int) (*Movie, error) {
	endpoint := fmt.Sprintf("%s/movie/%d?api_key=%s&language=fr-FR&append_to_response=keywords,credits", baseURL, tmdbID, url.QueryEscape(c.apiKey))

	resp, err := c.httpClient.Get(endpoint)
	if err != nil {
		// *url.Error affiche l'URL complète, donc la clé API : on ne garde que la cause.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return nil, fmt.Errorf("appel tmdb (film %d): %w", tmdbID, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrMovieNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tmdb a répondu avec le statut %d", resp.StatusCode)
	}

	var movie Movie
	if err := json.NewDecoder(resp.Body).Decode(&movie); err != nil {
		return nil, fmt.Errorf("décodage réponse tmdb: %w", err)
	}

	return &movie, nil
}
