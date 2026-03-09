// Package commands — commande new du CLI Yoimachi.
// Crée un nouveau projet depuis un template avec une configuration v2 pré-remplie.
package commands

import (
	"fmt"
	"os"
	"path/filepath"
)

// templateDir est le répertoire contenant les templates de projet.
const templateDir = "templates"

// NewCommand crée un répertoire projet avec un fichier yoimachi.yaml v2 pré-rempli.
// Usage : yoimachi new <nom-projet> [template]
// Le template par défaut est "symfony".
// Exigences : 7.1
func NewCommand(ctx *Context) error {
	// Vérifier qu'un nom de projet est fourni
	if len(ctx.Args) < 1 {
		return fmt.Errorf("usage : yoimachi new <nom-projet> [template]\n  exemple : yoimachi new mon-app symfony")
	}

	projectName := ctx.Args[0]

	// Template par défaut : symfony
	templateName := "symfony"
	if len(ctx.Args) >= 2 {
		templateName = ctx.Args[1]
	}

	// Vérifier que le répertoire projet n'existe pas déjà
	if _, err := os.Stat(projectName); err == nil {
		return fmt.Errorf("le répertoire %q existe déjà", projectName)
	}

	// Vérifier que le template existe
	tmplPath := filepath.Join(templateDir, templateName)
	if _, err := os.Stat(tmplPath); os.IsNotExist(err) {
		available, _ := listAvailableTemplates()
		return fmt.Errorf("template %q introuvable ; templates disponibles : %s", templateName, joinNames(available))
	}

	// Créer le répertoire projet
	if err := os.MkdirAll(projectName, 0o755); err != nil {
		return fmt.Errorf("impossible de créer le répertoire %q : %w", projectName, err)
	}

	// Copier le fichier yoimachi.yaml du template s'il existe,
	// sinon générer une configuration v2 par défaut.
	tmplConfig := filepath.Join(tmplPath, defaultConfigFile)
	destConfig := filepath.Join(projectName, defaultConfigFile)

	if _, err := os.Stat(tmplConfig); err == nil {
		// Copier le fichier template
		data, err := os.ReadFile(tmplConfig)
		if err != nil {
			return fmt.Errorf("impossible de lire le template : %w", err)
		}
		if err := os.WriteFile(destConfig, data, 0o644); err != nil {
			return fmt.Errorf("impossible d'écrire la configuration : %w", err)
		}
	} else {
		// Générer une configuration v2 par défaut
		config := generateDefaultConfig(projectName, templateName)
		if err := os.WriteFile(destConfig, []byte(config), 0o644); err != nil {
			return fmt.Errorf("impossible d'écrire la configuration : %w", err)
		}
	}

	fmt.Printf("✓ Projet %q créé avec le template %q\n", projectName, templateName)
	fmt.Printf("  → %s\n", destConfig)
	fmt.Printf("\nProchaines étapes :\n")
	fmt.Printf("  cd %s\n", projectName)
	fmt.Printf("  yoimachi validate\n")
	fmt.Printf("  yoimachi up\n")

	return nil
}

// listAvailableTemplates liste les templates disponibles dans le répertoire templates/.
func listAvailableTemplates() ([]string, error) {
	entries, err := os.ReadDir(templateDir)
	if err != nil {
		return nil, err
	}

	var templates []string
	for _, entry := range entries {
		if entry.IsDir() {
			templates = append(templates, entry.Name())
		}
	}
	return templates, nil
}

// generateDefaultConfig génère une configuration v2 par défaut pour un template donné.
func generateDefaultConfig(projectName, templateName string) string {
	return fmt.Sprintf(`version: 2

workspaces:
  local:
    destination: docker
    domain: %s.local
    app:
      type: %s
      runtime: frankenphp
      application_path: ./application
      document_root: public
      entrypoint: public/index.php
      php_version: "8.3"
    services:
      postgres:
        enabled: true
      redis:
        enabled: true
    env:
      APP_ENV: dev
`, projectName, templateName)
}
