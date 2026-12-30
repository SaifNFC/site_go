package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"demo/internal/repository"
	"demo/internal/services"
	"demo/internal/views"
)

// maxMemeGenre limite les suggestions en bas d'une fiche film.
const maxMemeGenre = 4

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
		Genres:      services.GroupByGenre(films), // avant le filtre : la colonne reste complète
		Total:       len(films),
		Genre:       c.Query("genre"),
		ParDecennie: c.Query("par") == "decennie",
	}
	if page.Genre != "" {
		films = services.FilterByGenre(films, page.Genre)
	} else {
		page.Seance = services.SeanceDuJour(films, time.Now())
	}
	if page.ParDecennie {
		page.Groupes = services.GroupByDecennie(films)
	} else {
		page.Groupes = services.GroupByGenre(films)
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

	film, err := h.filmService.Get(uint(id))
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

	c.Header("Content-Type", "text/html; charset=utf-8")
	_ = views.FilmDetailPage(film, services.MemeGenre(films, *film, maxMemeGenre)).Render(c.Request.Context(), c.Writer)
}
