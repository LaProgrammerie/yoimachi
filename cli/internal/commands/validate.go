// Package commands — commande validate du CLI Yoimachi.
// Valide la configuration et affiche un rapport de validation.
package commands

import (
	"fmt"
	"sort"

	engine "github.com/yoimachi/engine"
	"github.com/yoimachi/engine/parser"
)

// defaultConfigFile est le nom du fichier de configuration par défaut.
const defaultConfigFile = "yoimachi.yaml"

// defaultCatalogDir est le répertoire du catalogue par défaut.
const defaultCatalogDir = "catalog"

// defaultOutputDir est le répertoire de sortie Terraform par défaut.
const defaultOutputDir = "terraform"

// ValidateCommand valide la configuration et affiche le rapport.
// Exigences : 7.2, 12.4
func ValidateCommand(ctx *Context) error {
	// Déterminer le chemin du fichier de configuration
	configPath := defaultConfigFile
	if len(ctx.Args) > 0 {
		configPath = ctx.Args[0]
	}

	// Parser la configuration
	model, err := parser.Parse(configPath)
	if err != nil {
		return fmt.Errorf("erreur de parsing : %w", err)
	}

	// Valider le modèle normalisé
	validationErrors := parser.Validate(model)

	// Afficher le rapport de validation
	if len(validationErrors) > 0 {
		fmt.Printf("Validation échouée avec %d erreur(s) :\n\n", len(validationErrors))
		for _, ve := range validationErrors {
			fmt.Printf("  ✗ [%s] %s\n", ve.Path, ve.Message)
			if ve.Expected != "" {
				fmt.Printf("    attendu : %s\n", ve.Expected)
			}
			if ve.Got != "" {
				fmt.Printf("    obtenu  : %s\n", ve.Got)
			}
		}
		return fmt.Errorf("validation échouée : %d erreur(s) détectée(s)", len(validationErrors))
	}

	// Compter les workspaces et modules validés
	workspaceCount := len(model.Workspaces)
	moduleCount := countModules(model)

	// Trier les noms de workspaces pour un affichage déterministe
	wsNames := make([]string, 0, len(model.Workspaces))
	for name := range model.Workspaces {
		wsNames = append(wsNames, name)
	}
	sort.Strings(wsNames)

	fmt.Printf("✓ Configuration valide\n")
	fmt.Printf("  %d workspace(s) validé(s) : %s\n", workspaceCount, joinNames(wsNames))
	fmt.Printf("  %d module(s) référencé(s)\n", moduleCount)

	return nil
}

// countModules compte le nombre total de modules référencés dans le modèle.
func countModules(model *engine.NormalizedModel) int {
	modules := make(map[string]bool)
	for _, ws := range model.Workspaces {
		// Compter les services activés comme modules
		for name, svc := range ws.Services {
			if svc != nil && svc.Enabled {
				modules[name] = true
			}
		}
	}
	// Ajouter 1 pour le module applicatif si un app.type est défini
	for _, ws := range model.Workspaces {
		if ws.App.Type != "" {
			modules["app"] = true
			break
		}
	}
	return len(modules)
}

// joinNames joint les noms avec des virgules.
func joinNames(names []string) string {
	result := ""
	for i, name := range names {
		if i > 0 {
			result += ", "
		}
		result += name
	}
	return result
}
