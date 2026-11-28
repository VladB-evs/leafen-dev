package web

import (
	"embed"
	"encoding/json"
	"path"
)

// The database starters' words in every language the screens have them:
// the screens' own catalogs (src/locales/<language>/databaseStarters.json),
// which the translation passes fill as they fill every other, so a template
// the server makes — from the add window, an agent or the API — reads the
// same words the screens show.
//
//go:embed src/locales/*/databaseStarters.json
var starterWords embed.FS

// DatabaseStarterWords is a language's starter words by key, a group's keys
// joined with ".", as the screens' catalogs name them ("itemName.newIdea");
// none for a language the catalogs have no file for. English is the source:
// every key the others have, each saying what the templates are written in.
func DatabaseStarterWords(language string) map[string]string {
	raw, err := starterWords.ReadFile(path.Join("src/locales", language, "databaseStarters.json"))
	if err != nil {
		return nil
	}
	var tree map[string]any
	if json.Unmarshal(raw, &tree) != nil {
		return nil
	}
	words := map[string]string{}
	var walk func(prefix string, node map[string]any)
	walk = func(prefix string, node map[string]any) {
		for key, value := range node {
			switch value := value.(type) {
			case string:
				words[prefix+key] = value
			case map[string]any:
				walk(prefix+key+".", value)
			}
		}
	}
	walk("", tree)
	return words
}
