// Package commands — commande plan du CLI Yoimachi.
// Génère les fichiers Terraform puis exécute terraform plan.
package commands

import (
	"fmt"

	"github.com/yoimachi/engine/runner"
)

// PlanCommand génère les fichiers Terraform puis invoque terraform plan.
// Exigences : 7.4
func PlanCommand(ctx *Context) error {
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

	// Exécuter terraform plan
	fmt.Printf("→ Exécution de %s plan...\n", r.Binary)
	result, err := r.Plan()
	if err != nil {
		return fmt.Errorf("erreur lors du plan : %w", err)
	}

	// Afficher la sortie du plan
	if result.Stdout != "" {
		fmt.Println(result.Stdout)
	}

	return nil
}
