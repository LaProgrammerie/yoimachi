// Package commands — commande status du CLI Yoimachi.
// Affiche l'état courant de l'infrastructure via terraform show.
package commands

import (
	"fmt"

	"github.com/yoimachi/engine/runner"
)

// StatusCommand affiche l'état courant de l'infrastructure
// en exécutant terraform show dans le répertoire de sortie.
// Exigences : 8.3
func StatusCommand(ctx *Context) error {
	outputDir := defaultOutputDir

	// Créer le runner Terraform
	r, err := runner.NewRunner(outputDir)
	if err != nil {
		return fmt.Errorf("erreur d'initialisation du runner : %w", err)
	}

	// Exécuter terraform show
	fmt.Printf("→ État de l'infrastructure (%s show dans %s/)\n\n", r.Binary, outputDir)
	result, err := r.Show()
	if err != nil {
		return fmt.Errorf("erreur lors de l'affichage de l'état : %w", err)
	}

	// Afficher la sortie
	if result.Stdout != "" {
		fmt.Println(result.Stdout)
	} else {
		fmt.Printf("Aucun état Terraform trouvé dans %s/\n", outputDir)
		fmt.Printf("Exécutez 'yoimachi up' pour déployer l'infrastructure.\n")
	}

	return nil
}
