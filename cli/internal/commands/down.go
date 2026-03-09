// Package commands — commande down du CLI Yoimachi.
// Invoque terraform destroy pour détruire l'infrastructure.
package commands

import (
	"fmt"

	"github.com/yoimachi/engine/runner"
)

// DownCommand invoque terraform destroy sur les fichiers générés.
// Exigences : 8.1
func DownCommand(ctx *Context) error {
	outputDir := defaultOutputDir

	// Créer le runner Terraform
	r, err := runner.NewRunner(outputDir)
	if err != nil {
		return fmt.Errorf("erreur d'initialisation du runner : %w", err)
	}

	// Exécuter terraform destroy
	fmt.Printf("→ Exécution de %s destroy...\n", r.Binary)
	result, err := r.Destroy()
	if err != nil {
		return fmt.Errorf("erreur lors de la destruction : %w", err)
	}

	// Afficher la sortie
	if result.Stdout != "" {
		fmt.Println(result.Stdout)
	}

	fmt.Printf("✓ Infrastructure détruite avec succès\n")
	return nil
}
