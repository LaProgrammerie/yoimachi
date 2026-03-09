// Package commands — fonctions utilitaires partagées entre les commandes.
package commands

import (
	"fmt"
	"sort"
	"strings"

	engine "github.com/yoimachi/engine"
)

// selectWorkspace sélectionne le workspace cible dans le modèle.
// Si workspace est vide et qu'un seul workspace existe, il est sélectionné par défaut.
// Si workspace est vide et que plusieurs workspaces existent, une erreur est retournée.
// Exigences : 9.1, 9.2, 9.3, 9.4
func selectWorkspace(model *engine.NormalizedModel, workspace string) (*engine.NormalizedWorkspace, error) {
	// Lister les workspaces disponibles (triés pour le déterminisme)
	wsNames := make([]string, 0, len(model.Workspaces))
	for name := range model.Workspaces {
		wsNames = append(wsNames, name)
	}
	sort.Strings(wsNames)

	// Si un workspace est spécifié, le chercher
	if workspace != "" {
		ws, ok := model.Workspaces[workspace]
		if !ok {
			return nil, fmt.Errorf(
				"workspace %q introuvable ; workspaces disponibles : %s",
				workspace, strings.Join(wsNames, ", "),
			)
		}
		return ws, nil
	}

	// Aucun workspace spécifié — sélection automatique
	if len(model.Workspaces) == 1 {
		// Un seul workspace → sélection par défaut
		for _, ws := range model.Workspaces {
			return ws, nil
		}
	}

	// Plusieurs workspaces → demander une sélection
	return nil, fmt.Errorf(
		"plusieurs workspaces disponibles, veuillez en spécifier un avec --workspace : %s",
		strings.Join(wsNames, ", "),
	)
}
