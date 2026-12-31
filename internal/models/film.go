package models

type Film struct {
	ID        uint   `gorm:"primaryKey"`
	TMDBID    int    `gorm:"uniqueIndex;not null"`
	Titre     string `gorm:"not null"`
	Annee     int
	PosterURL string
	Synopsis  string
	// GenrePrincipal est le premier genre renvoyé par TMDB, rempli par la sync.
	GenrePrincipal string
	// GenresSecondaires contient les genres suivants (2 au maximum). jsonb évite une
	// table de liaison pour si peu de valeurs.
	GenresSecondaires []string `gorm:"type:jsonb;serializer:json"`
	// Themes contient les mots-clés TMDB. Ils servent seulement à rapprocher les films
	// entre eux : jamais affichés, ni exposés par l'API (json:"-").
	Themes []string `gorm:"type:jsonb;serializer:json" json:"-"`
	// Saga est la collection TMDB du film. Comme Themes, elle sert seulement aux suggestions.
	Saga string `json:"-"`
	// Pays contient les pays d'origine (codes TMDB). Sert seulement aux suggestions.
	Pays         []string `gorm:"type:jsonb;serializer:json" json:"-"`
	Realisateurs []string `gorm:"type:jsonb;serializer:json"`
	// Duree est en minutes, 0 si inconnue.
	Duree int
	// NoteTMDB est la moyenne sur 10 à la dernière sync, 0 sans vote. À ne pas confondre
	// avec Note, celle des utilisateurs.
	NoteTMDB float64
}

// Genres renvoie le genre principal suivi des secondaires.
func (f Film) Genres() []string {
	if f.GenrePrincipal == "" {
		return nil
	}
	return append([]string{f.GenrePrincipal}, f.GenresSecondaires...)
}
