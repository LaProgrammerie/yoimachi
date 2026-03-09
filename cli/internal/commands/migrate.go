// Package commands — commande migrate du CLI Yoimachi.
// Convertit un fichier de configuration V1 en V2 via le Pretty Printer.
package commands

import (
	"fmt"
	"os"
	"strings"

	"github.com/yoimachi/engine/parser"
)

// defaultMigrateOutput est le suffixe par défaut pour le fichier de sortie migré.
const defaultMigrateOutput = "yoimachi.v2.yaml"

// MigrateCommand parse un fichier Configuration V1, le convertit en V2
// via le Pretty Printer et écrit le résultat.
// Usage : yoimachi migrate [fichier-v1] [--output fichier-v2]
// Exigences : 2.3, 2.4, 7.6
func MigrateCommand(ctx *Context) error {
	// Déterminer le fichier d'entrée
	inputPath := defaultConfigFile
	if len(ctx.Args) > 0 && !strings.HasPrefix(ctx.Args[0], "-") {
		inputPath = ctx.Args[0]
	}

	// Déterminer le fichier de sortie
	outputPath := defaultMigrateOutput
	for i, arg := range ctx.Args {
		if (arg == "--output" || arg == "-o") && i+1 < len(ctx.Args) {
			outputPath = ctx.Args[i+1]
			break
		}
		if strings.HasPrefix(arg, "--output=") {
			outputPath = strings.TrimPrefix(arg, "--output=")
			break
		}
	}

	// Parser le fichier d'entrée (V1 ou V2)
	model, err := parser.Parse(inputPath)
	if err != nil {
		return fmt.Errorf("erreur de parsing de %q : %w", inputPath, err)
	}

	// Vérifier que c'est bien un fichier V1
	if model.SourceVersion == 2 {
		fmt.Printf("ℹ Le fichier %q est déjà au format V2\n", inputPath)
	}

	// Convertir en V2 via le Pretty Printer
	v2Bytes, err := parser.PrettyPrint(model)
	if err != nil {
		return fmt.Errorf("erreur de conversion en V2 : %w", err)
	}

	// Écrire le résultat
	if err := os.WriteFile(outputPath, v2Bytes, 0o644); err != nil {
		return fmt.Errorf("impossible d'écrire %q : %w", outputPath, err)
	}

	fmt.Printf("✓ Configuration migrée vers V2\n")
	fmt.Printf("  entrée  : %s (v%d)\n", inputPath, model.SourceVersion)
	fmt.Printf("  sortie  : %s (v2)\n", outputPath)

	return nil
}
