package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"demo/internal/repository"
	"demo/internal/services"
	"demo/internal/views"
)

// Nombre maximum de films dans les sections en bas d'une fiche.
const (
	maxMemeEsprit      = 4
	maxMemeRealisateur = 4
)

type PageHandler struct {
	filmService *services.FilmService
}

func NewPageHandler(filmService *services.FilmService) *PageHandler {
	return &PageHandler{filmService: filmService}
}

func (h *PageHandler) Films(c *gin.Context) {
	films, err := h.filmService.Catalogue()
	if err != nil {
		c.String(http.StatusInternalServerError, "erreur interne")
		return
	}

	page := views.Catalogue{
		Genres:      services.CountGenres(films), // avant le filtre : la colonne reste complète
		Recherche:   strings.TrimSpace(c.Query("q")),
		Realisateur: c.Query("realisateur"),
		ParDecennie: c.Query("par") == "decennie",
	}
	if page.Recherche != "" {
		if films = services.SearchByTitre(films, page.Recherche); len(films) > 0 {
			page.Groupes = []services.FilmGroup{{Titre: "Films trouvés", Films: films}}
		}
	} else if page.Realisateur != "" {
		if films = services.FilterByRealisateur(films, page.Realisateur); len(films) > 0 {
			page.Groupes = []services.FilmGroup{{Titre: "Dans le catalogue", Films: films}}
		}
	} else {
		page.Genre = c.Query("genre")
		if page.Genre != "" {
			films = services.FilterByGenre(films, page.Genre)
		} else {
			page.Seance = services.SeanceDuJour(films, time.Now())
		}
		switch {
		case page.ParDecennie:
			page.Groupes = services.GroupByDecennie(films)
		case page.Genre == "":
			page.Groupes = services.GroupByGenre(films)
			// L'accueil ne montre qu'une ligne par genre : sans mélange, toujours les plus anciens.
			services.Melanger(page.Groupes)
		case len(films) > 0:
			// Un seul groupe : sinon les films trouvés par genre secondaire iraient sous un autre titre.
			page.Groupes = []services.FilmGroup{{Titre: page.Genre, Films: films}}
		}
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	_ = views.FilmsPage(page).Render(c.Request.Context(), c.Writer)
}

func (h *PageHandler) FilmDetail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.String(http.StatusBadRequest, "id invalide")
		return
	}

	film, err := h.filmService.GetDuCatalogue(uint(id))
	if err != nil {
		if errors.Is(err, repository.ErrFilmNotFound) {
			c.Header("Content-Type", "text/html; charset=utf-8")
			c.Status(http.StatusNotFound)
			_ = views.FilmNotFoundPage().Render(c.Request.Context(), c.Writer)
			return
		}
		c.String(http.StatusInternalServerError, "erreur interne")
		return
	}

	films, err := h.filmService.Catalogue()
	if err != nil {
		c.String(http.StatusInternalServerError, "erreur interne")
		return
	}

	memeRealisateur := services.MemeRealisateur(films, *film, maxMemeRealisateur)

	c.Header("Content-Type", "text/html; charset=utf-8")
	_ = views.FilmDetailPage(
		film,
		services.MemeSaga(films, *film),
		services.MemeEsprit(films, *film, maxMemeEsprit, memeRealisateur...),
		memeRealisateur,
	).Render(c.Request.Context(), c.Writer)
}
