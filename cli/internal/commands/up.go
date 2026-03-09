// Package commands — commande up du CLI Yoimachi.
// Génère les fichiers Terraform puis exécute terraform apply.
package commands

import (
	"fmt"

	"github.com/yoimachi/engine/runner"
)

// UpCommand génère les fichiers Terraform puis invoque terraform apply.
// Exigences : 7.5
func UpCommand(ctx *Context) error {
	configPath := defaultConfigFile
	if len(ctx.Args) > 0 {
		configPath = ctx.Args[0]
	}

	outputDir := defaultOutputDir

	// Générer les fichiers Terraform
	outputDir, err := runCompositionPipeline(configPath, ctx.Workspace, outputDir, true)
	if err != nil {
		return err
	}

	fmt.Printf("✓ Fichiers Terraform générés dans %s/\n", outputDir)

	// Créer le runner Terraform
	r, err := runner.NewRunner(outputDir)
	if err != nil {
		return fmt.Errorf("erreur d'initialisation du runner : %w", err)
	}

	// Exécuter terraform init
	fmt.Printf("→ Initialisation de %s...\n", r.Binary)
	if _, err := r.Init(); err != nil {
		return fmt.Errorf("erreur lors de l'initialisation : %w", err)
	}

	// Exécuter terraform apply
	fmt.Printf("→ Exécution de %s apply...\n", r.Binary)
	result, err := r.Apply()
	if err != nil {
		return fmt.Errorf("erreur lors du déploiement : %w", err)
	}

	// Afficher la sortie
	if result.Stdout != "" {
		fmt.Println(result.Stdout)
	}

	fmt.Printf("✓ Infrastructure déployée avec succès\n")
	return nil
}
