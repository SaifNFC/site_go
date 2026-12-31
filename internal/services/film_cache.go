package services

import (
	"slices"
	"sync"
	"time"

	"demo/internal/models"
)

// delaiVerif espace les vérifications en base : c'est le retard maximal d'affichage d'un
// changement, et ce qui garde le site rapide quand la base ne répond plus.
const delaiVerif = 30 * time.Second

// cacheFilms garde le catalogue en mémoire et ne le recharge que si la table a changé.
// Chaque page a besoin de tout le catalogue : le relire à chaque fois épuise le quota de
// transfert de Neon. Chaque pod a son cache.
type cacheFilms struct {
	version func() (string, error) // change dès qu'un film est ajouté, modifié ou supprimé
	charger func() ([]models.Film, error)

	mu             sync.Mutex
	films          []models.Film
	versionLue     string
	prochaineVerif time.Time
}

// lire renvoie une copie : l'appelant peut la trier ou la filtrer. Si la base ne répond
// plus, l'ancien catalogue reste servi.
func (c *cacheFilms) lire(maintenant time.Time) ([]models.Film, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.films == nil || !maintenant.Before(c.prochaineVerif) {
		if err := c.actualiser(); err != nil && c.films == nil {
			return nil, err
		}
		c.prochaineVerif = maintenant.Add(delaiVerif)
	}
	return slices.Clone(c.films), nil
}

func (c *cacheFilms) actualiser() error {
	// Version lue avant les films : un changement entre les deux sera vu la fois suivante.
	version, err := c.version()
	if err != nil {
		return err
	}
	if c.films != nil && version == c.versionLue {
		return nil
	}
	films, err := c.charger()
	if err != nil {
		return err
	}
	c.films, c.versionLue = films, version
	return nil
}
