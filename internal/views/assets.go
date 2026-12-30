package views

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sync"
)

const staticDir = "web/static"

var versions sync.Map // chemin -> URL versionnée

// staticURL ajoute à l'URL d'un fichier statique une empreinte de son contenu.
// Sans ça, le navigateur peut garder un ancien CSS avec une page plus récente.
// L'empreinte est calculée une fois par fichier, donc identique entre les pods.
func staticURL(chemin string) string {
	if u, ok := versions.Load(chemin); ok {
		return u.(string)
	}
	u := "/static/" + chemin
	contenu, err := os.ReadFile(filepath.Join(staticDir, chemin))
	if err != nil {
		return u // sans empreinte, le fichier reste servi normalement
	}
	somme := sha256.Sum256(contenu)
	u += "?v=" + hex.EncodeToString(somme[:6])
	versions.Store(chemin, u)
	return u
}
