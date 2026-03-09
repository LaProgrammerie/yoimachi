package engine_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/yoimachi/engine/catalog"
	"github.com/yoimachi/engine/generator"
	"github.com/yoimachi/engine/parser"
	"github.com/yoimachi/engine/planner"
	"github.com/yoimachi/engine/resolver"
)

// snapshotExample décrit un exemple de régression avec son répertoire d'entrée,
// le workspace cible et le répertoire contenant les fichiers attendus.
type snapshotExample struct {
	Name      string // nom de l'exemple (ex: "symfony-docker")
	InputDir  string // chemin vers le répertoire input/
	Expected  string // chemin vers le répertoire expected/
	Workspace string // nom du workspace à tester
}

// findWorkspaceRoot remonte l'arborescence depuis le répertoire courant
// pour trouver la racine du projet (contenant catalog/ et examples/).
func findWorkspaceRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("impossible de déterminer le répertoire courant : %w", err)
	}

	for {
		// Vérifier la présence des répertoires catalog/ et examples/.
		catalogPath := filepath.Join(dir, "catalog")
		examplesPath := filepath.Join(dir, "examples")
		if isDir(catalogPath) && isDir(examplesPath) {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("racine du workspace introuvable (catalog/ et examples/ absents)")
		}
		dir = parent
	}
}

// isDir vérifie si le chemin donné est un répertoire existant.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// runPipeline exécute le pipeline complet de composition pour un fichier
// de configuration donné et retourne les fichiers Terraform générés.
func runPipeline(configPath, catalogDir, workspaceName string) (map[string][]byte, error) {
	// 1. Parser la configuration YAML.
	model, err := parser.Parse(configPath)
	if err != nil {
		return nil, fmt.Errorf("parsing de %s : %w", configPath, err)
	}

	// 2. Valider le modèle normalisé.
	validationErrors := parser.Validate(model)
	if len(validationErrors) > 0 {
		msgs := make([]string, len(validationErrors))
		for i, ve := range validationErrors {
			msgs[i] = ve.Message
		}
		return nil, fmt.Errorf("erreurs de validation : %s", strings.Join(msgs, "; "))
	}

	// 3. Sélectionner le workspace cible.
	ws, ok := model.Workspaces[workspaceName]
	if !ok {
		available := make([]string, 0, len(model.Workspaces))
		for name := range model.Workspaces {
			available = append(available, name)
		}
		sort.Strings(available)
		return nil, fmt.Errorf("workspace %q introuvable ; disponibles : %s",
			workspaceName, strings.Join(available, ", "))
	}

	// 4. Charger le catalogue.
	cat, err := catalog.Load(catalogDir)
	if err != nil {
		return nil, fmt.Errorf("chargement du catalogue : %w", err)
	}

	// 5. Résoudre la stack.
	resolvedStack, err := resolver.ResolveStack(cat, ws)
	if err != nil {
		return nil, fmt.Errorf("résolution de la stack : %w", err)
	}

	// 6. Résoudre les modules.
	resolvedModules, err := resolver.ResolveModules(cat, resolvedStack.Modules, ws.Destination)
	if err != nil {
		return nil, fmt.Errorf("résolution des modules : %w", err)
	}

	// 7. Construire le graphe de dépendances.
	graph, err := planner.BuildGraph(resolvedModules)
	if err != nil {
		return nil, fmt.Errorf("construction du graphe : %w", err)
	}

	// 8. Générer le plan de composition.
	plan, err := planner.Plan(graph, ws)
	if err != nil {
		return nil, fmt.Errorf("planification : %w", err)
	}

	// 9. Générer les fichiers Terraform en mémoire.
	files, err := generator.GenerateToBytes(plan)
	if err != nil {
		return nil, fmt.Errorf("génération Terraform : %w", err)
	}

	return files, nil
}

// updateSnapshots indique si les fichiers de référence doivent être mis à jour.
// Activé via la variable d'environnement UPDATE_SNAPSHOTS=1.
func updateSnapshots() bool {
	return os.Getenv("UPDATE_SNAPSHOTS") == "1"
}

// TestSnapshot_Examples compare la sortie générée pour chaque exemple
// avec les fichiers de référence dans expected/.
//
// Exigences validées : 6.2, 6.3
func TestSnapshot_Examples(t *testing.T) {
	root, err := findWorkspaceRoot()
	if err != nil {
		t.Fatalf("impossible de trouver la racine du workspace : %v", err)
	}

	catalogDir := filepath.Join(root, "catalog")

	// Définir les exemples de régression à tester.
	examples := []snapshotExample{
		{
			Name:      "symfony-docker",
			InputDir:  filepath.Join(root, "examples", "symfony-docker", "input"),
			Expected:  filepath.Join(root, "examples", "symfony-docker", "expected"),
			Workspace: "local",
		},
		{
			Name:      "php-api-lambda",
			InputDir:  filepath.Join(root, "examples", "php-api-lambda", "input"),
			Expected:  filepath.Join(root, "examples", "php-api-lambda", "expected"),
			Workspace: "prod",
		},
	}

	for _, ex := range examples {
		t.Run(ex.Name, func(t *testing.T) {
			configPath := filepath.Join(ex.InputDir, "yoimachi.yaml")

			// Exécuter le pipeline complet.
			generated, err := runPipeline(configPath, catalogDir, ex.Workspace)
			if err != nil {
				t.Fatalf("pipeline échoué pour %s : %v", ex.Name, err)
			}

			if updateSnapshots() {
				// Mode mise à jour : écrire les fichiers générés comme nouvelles références.
				writeSnapshots(t, ex.Expected, generated)
				t.Logf("snapshots mis à jour pour %s", ex.Name)
				return
			}

			// Mode comparaison : vérifier chaque fichier attendu.
			compareSnapshots(t, ex.Expected, generated)
		})
	}
}

// writeSnapshots écrit les fichiers générés dans le répertoire de référence.
func writeSnapshots(t *testing.T, expectedDir string, generated map[string][]byte) {
	t.Helper()

	// Créer le répertoire expected/ s'il n'existe pas.
	if err := os.MkdirAll(expectedDir, 0o755); err != nil {
		t.Fatalf("impossible de créer le répertoire %s : %v", expectedDir, err)
	}

	// Créer le sous-répertoire modules/ (convention de la génération).
	modulesDir := filepath.Join(expectedDir, "modules")
	if err := os.MkdirAll(modulesDir, 0o755); err != nil {
		t.Fatalf("impossible de créer le répertoire %s : %v", modulesDir, err)
	}

	for name, content := range generated {
		filePath := filepath.Join(expectedDir, name)

		// Créer les sous-répertoires si nécessaire.
		dir := filepath.Dir(filePath)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("impossible de créer le répertoire %s : %v", dir, err)
		}

		if err := os.WriteFile(filePath, content, 0o644); err != nil {
			t.Fatalf("impossible d'écrire le snapshot %s : %v", filePath, err)
		}
	}
}

// compareSnapshots compare les fichiers générés avec les fichiers de référence.
// Affiche un diff clair en cas de divergence.
func compareSnapshots(t *testing.T, expectedDir string, generated map[string][]byte) {
	t.Helper()

	// Lister les fichiers attendus (fichiers .tf dans expected/).
	expectedFiles, err := listExpectedFiles(expectedDir)
	if err != nil {
		t.Fatalf("impossible de lister les fichiers attendus dans %s : %v", expectedDir, err)
	}

	// Vérifier que chaque fichier attendu est présent dans la sortie générée.
	for _, relPath := range expectedFiles {
		expectedContent, err := os.ReadFile(filepath.Join(expectedDir, relPath))
		if err != nil {
			t.Fatalf("impossible de lire le fichier attendu %s : %v", relPath, err)
		}

		generatedContent, ok := generated[relPath]
		if !ok {
			t.Errorf("fichier attendu %q absent de la sortie générée", relPath)
			continue
		}

		if !bytes.Equal(expectedContent, generatedContent) {
			t.Errorf("fichier %q diffère du snapshot :\n--- attendu ---\n%s\n--- généré ---\n%s",
				relPath, string(expectedContent), string(generatedContent))
		}
	}

	// Vérifier qu'il n'y a pas de fichiers générés inattendus.
	generatedNames := make([]string, 0, len(generated))
	for name := range generated {
		generatedNames = append(generatedNames, name)
	}
	sort.Strings(generatedNames)

	expectedSet := make(map[string]bool, len(expectedFiles))
	for _, f := range expectedFiles {
		expectedSet[f] = true
	}

	for _, name := range generatedNames {
		if !expectedSet[name] {
			t.Errorf("fichier généré inattendu %q (absent des snapshots)", name)
		}
	}
}

// listExpectedFiles retourne la liste des fichiers .tf relatifs au répertoire donné.
func listExpectedFiles(dir string) ([]string, error) {
	var files []string

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(info.Name(), ".tf") {
			return nil
		}

		relPath, err := filepath.Rel(dir, path)
		if err != nil {
			return fmt.Errorf("chemin relatif pour %s : %w", path, err)
		}
		files = append(files, relPath)
		return nil
	})

	sort.Strings(files)
	return files, err
}
