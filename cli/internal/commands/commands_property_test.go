package commands

import (
	"strings"
	"testing"

	engine "github.com/yoimachi/engine"
	"github.com/yoimachi/engine/testutil"
	"pgregory.net/rapid"
)

// Feature: yoimachi-platform, Property 22: Sélection de workspace par flag
//
// Pour tout NormalizedModel avec plusieurs workspaces, selectWorkspace avec un
// nom de workspace valide doit retourner ce workspace. selectWorkspace avec un
// nom invalide doit retourner une erreur listant les workspaces disponibles.
//
// **Validates: Requirements 9.1**
func TestProperty_P22_SelectWorkspaceByFlag(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Générer un modèle avec au moins 2 workspaces pour tester tous les cas.
		model := testutil.GenNormalizedModel(t)

		// S'assurer qu'on a au moins 2 workspaces pour les cas multi-workspace.
		for len(model.Workspaces) < 2 {
			model = testutil.GenNormalizedModel(t)
		}

		// Collecter les noms de workspaces disponibles.
		wsNames := make([]string, 0, len(model.Workspaces))
		for name := range model.Workspaces {
			wsNames = append(wsNames, name)
		}

		// --- Cas 1 : nom de workspace valide → retourne le bon workspace ---
		validName := rapid.SampledFrom(wsNames).Draw(t, "valid_workspace")
		ws, err := selectWorkspace(model, validName)
		if err != nil {
			t.Fatalf("selectWorkspace avec un nom valide %q a retourné une erreur : %v", validName, err)
		}
		if ws == nil {
			t.Fatalf("selectWorkspace avec un nom valide %q a retourné nil", validName)
		}
		// Vérifier que c'est bien le workspace demandé.
		expected := model.Workspaces[validName]
		if ws != expected {
			t.Fatalf("selectWorkspace(%q) a retourné un workspace différent de celui attendu", validName)
		}

		// --- Cas 2 : nom de workspace invalide → erreur avec liste des disponibles ---
		invalidName := rapid.StringMatching(`[a-z]{8,15}_invalid`).Draw(t, "invalid_workspace")
		// S'assurer que le nom n'existe pas dans le modèle.
		if _, exists := model.Workspaces[invalidName]; exists {
			return // Cas extrêmement improbable, on passe.
		}
		_, err = selectWorkspace(model, invalidName)
		if err == nil {
			t.Fatalf("selectWorkspace avec un nom invalide %q n'a pas retourné d'erreur", invalidName)
		}
		// Vérifier que l'erreur mentionne les workspaces disponibles.
		errMsg := err.Error()
		for _, name := range wsNames {
			if !strings.Contains(errMsg, name) {
				t.Fatalf("l'erreur pour workspace invalide ne mentionne pas le workspace disponible %q : %s", name, errMsg)
			}
		}

		// --- Cas 3 : flag vide avec plusieurs workspaces → erreur ---
		_, err = selectWorkspace(model, "")
		if err == nil {
			t.Fatalf("selectWorkspace avec flag vide et %d workspaces n'a pas retourné d'erreur", len(model.Workspaces))
		}
		errMsg = err.Error()
		for _, name := range wsNames {
			if !strings.Contains(errMsg, name) {
				t.Fatalf("l'erreur multi-workspace ne mentionne pas le workspace %q : %s", name, errMsg)
			}
		}
	})
}

// Feature: yoimachi-platform, Property 22: Sélection de workspace par flag
//
// Cas complémentaire : un seul workspace avec flag vide → sélection automatique.
//
// **Validates: Requirements 9.1**
func TestProperty_P22_SelectWorkspaceAutoSelect(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Générer un workspace unique.
		ws := testutil.GenNormalizedWorkspace(t)
		wsName := ws.Name

		model := &engine.NormalizedModel{
			SourceVersion: 2,
			Workspaces: map[string]*engine.NormalizedWorkspace{
				wsName: ws,
			},
		}

		// Flag vide avec un seul workspace → sélection automatique.
		result, err := selectWorkspace(model, "")
		if err != nil {
			t.Fatalf("selectWorkspace avec flag vide et un seul workspace a retourné une erreur : %v", err)
		}
		if result == nil {
			t.Fatalf("selectWorkspace avec flag vide et un seul workspace a retourné nil")
		}
		if result != ws {
			t.Fatalf("selectWorkspace n'a pas retourné le workspace unique attendu")
		}
	})
}
