// Package commands — commande generate du CLI Yoimachi.
// Exécute le pipeline de composition et écrit les fichiers Terraform.
package commands

import (
	"fmt"

	"github.com/yoimachi/engine/catalog"
	"github.com/yoimachi/engine/generator"
	"github.com/yoimachi/engine/parser"
	"github.com/yoimachi/engine/planner"
	"github.com/yoimachi/engine/resolver"
)

// GenerateCommand exécute le Moteur_Composition et écrit les fichiers Terraform.
// Exigences : 7.3
func GenerateCommand(ctx *Context) error {
	configPath := defaultConfigFile
	if len(ctx.Args) > 0 {
		configPath = ctx.Args[0]
	}

	outputDir := defaultOutputDir

	// Exécuter le pipeline de composition et écrire les fichiers
	_, err := runCompositionPipeline(configPath, ctx.Workspace, outputDir, true)
	if err != nil {
		return err
	}

	fmt.Printf("✓ Fichiers Terraform générés dans %s/\n", outputDir)
	return nil
}

// runCompositionPipeline exécute le pipeline complet de composition :
// parsing → résolution d'héritage → chargement catalogue → résolution stack →
// résolution modules → construction graphe → plan → génération.
// Si writeFiles est true, les fichiers sont écrits sur disque.
// Retourne le répertoire de sortie effectif.
func runCompositionPipeline(configPath, workspace, outputDir string, writeFiles bool) (string, error) {
	// 1. Parser la configuration
	model, err := parser.Parse(configPath)
	if err != nil {
		return "", fmt.Errorf("erreur de parsing : %w", err)
	}

	// 2. Valider le modèle
	validationErrors := parser.Validate(model)
	if len(validationErrors) > 0 {
		return "", fmt.Errorf("validation échouée : %d erreur(s) détectée(s)", len(validationErrors))
	}

	// 3. Sélectionner le workspace cible
	ws, err := selectWorkspace(model, workspace)
	if err != nil {
		return "", err
	}

	// 4. Charger le catalogue
	cat, err := catalog.Load(defaultCatalogDir)
	if err != nil {
		return "", fmt.Errorf("erreur de chargement du catalogue : %w", err)
	}

	// 5. Résoudre la stack
	resolvedStack, err := resolver.ResolveStack(cat, ws)
	if err != nil {
		return "", fmt.Errorf("erreur de résolution de stack : %w", err)
	}

	// 6. Résoudre les modules
	resolvedModules, err := resolver.ResolveModules(cat, resolvedStack.Modules, ws.Destination)
	if err != nil {
		return "", fmt.Errorf("erreur de résolution des modules : %w", err)
	}

	// 7. Construire le graphe de dépendances
	graph, err := planner.BuildGraph(resolvedModules)
	if err != nil {
		return "", fmt.Errorf("erreur de construction du graphe : %w", err)
	}

	// 8. Générer le plan de composition
	plan, err := planner.Plan(graph, ws)
	if err != nil {
		return "", fmt.Errorf("erreur de planification : %w", err)
	}

	// 9. Générer les fichiers Terraform
	if writeFiles {
		if err := generator.Generate(plan, outputDir); err != nil {
			return "", fmt.Errorf("erreur de génération : %w", err)
		}
	}

	return outputDir, nil
}
