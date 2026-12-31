package services

import (
	"slices"
	"sync"
	"time"

	"demo/internal/models"
)

// dureeCache borne le retard d'affichage d'un film ajouté. Chaque page a besoin de tout le
// catalogue : sans cache, le relire à chaque fois épuise le quota de transfert de Neon.
const dureeCache = time.Hour

// cacheFilms garde le catalogue en mémoire. Chaque pod a le sien.
type cacheFilms struct {
	charger func() ([]models.Film, error)

	mu     sync.Mutex
	films  []models.Film
	expire time.Time
}

// lire renvoie une copie : l'appelant peut la trier ou la filtrer. Si la base ne répond
// plus, l'ancien catalogue reste servi.
func (c *cacheFilms) lire(maintenant time.Time) ([]models.Film, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if maintenant.After(c.expire) {
		films, err := c.charger()
		if err != nil && c.films == nil {
			return nil, err
		}
		if err == nil {
			c.films, c.expire = films, maintenant.Add(dureeCache)
		}
	}
	return slices.Clone(c.films), nil
}
