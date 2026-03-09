// Package commands — commande logs du CLI Yoimachi.
// Affiche les logs agrégés des conteneurs Docker du workspace courant.
package commands

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// LogsCommand affiche les logs agrégés des conteneurs Docker du workspace.
// Utilise docker compose logs si un docker-compose.yml est présent,
// sinon tente docker logs sur les conteneurs du projet.
// Exigences : 8.2
func LogsCommand(ctx *Context) error {
	// Déterminer le répertoire de travail (output Terraform du workspace)
	workDir := defaultOutputDir

	// Vérifier si docker est disponible
	if _, err := exec.LookPath("docker"); err != nil {
		return fmt.Errorf("docker n'est pas installé ; installez Docker (https://docs.docker.com/get-docker/)")
	}

	// Vérifier si un fichier docker-compose existe dans le répertoire de travail
	composeFile := filepath.Join(workDir, "docker-compose.yml")
	composeFileAlt := filepath.Join(workDir, "docker-compose.yaml")

	if fileExists(composeFile) || fileExists(composeFileAlt) {
		return runDockerComposeLogs(workDir, ctx.Args)
	}

	// Sinon, afficher les logs des conteneurs Docker filtrés par label ou nom de projet
	return runDockerLogs(ctx.Args)
}

// runDockerComposeLogs exécute docker compose logs dans le répertoire donné.
func runDockerComposeLogs(workDir string, extraArgs []string) error {
	args := []string{"compose", "logs", "--follow", "--tail=100"}
	args = append(args, extraArgs...)

	cmd := exec.Command("docker", args...)
	cmd.Dir = workDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("→ Affichage des logs Docker Compose (%s)\n\n", workDir)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("erreur lors de l'affichage des logs : %w", err)
	}

	return nil
}

// runDockerLogs affiche les logs des conteneurs Docker en cours d'exécution.
// Filtre les conteneurs par le label "managed-by=yoimachi" ou affiche tous les conteneurs.
func runDockerLogs(extraArgs []string) error {
	// Lister les conteneurs en cours d'exécution
	listCmd := exec.Command("docker", "ps", "--format", "{{.Names}}")
	out, err := listCmd.Output()
	if err != nil {
		return fmt.Errorf("impossible de lister les conteneurs Docker : %w", err)
	}

	containers := parseContainerNames(string(out))
	if len(containers) == 0 {
		fmt.Printf("Aucun conteneur Docker en cours d'exécution\n")
		return nil
	}

	// Afficher les logs de chaque conteneur
	fmt.Printf("→ Affichage des logs de %d conteneur(s)\n\n", len(containers))
	for _, name := range containers {
		args := []string{"logs", "--tail=50", name}
		args = append(args, extraArgs...)

		cmd := exec.Command("docker", args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		fmt.Printf("--- %s ---\n", name)
		_ = cmd.Run() // Ignorer les erreurs individuelles
	}

	return nil
}

// parseContainerNames extrait les noms de conteneurs depuis la sortie de docker ps.
func parseContainerNames(output string) []string {
	var names []string
	for _, line := range splitLines(output) {
		if line != "" {
			names = append(names, line)
		}
	}
	return names
}

// splitLines découpe une chaîne en lignes non vides.
func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			line := s[start:i]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			if line != "" {
				lines = append(lines, line)
			}
			start = i + 1
		}
	}
	// Dernière ligne sans newline
	if start < len(s) {
		line := s[start:]
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// fileExists vérifie si un fichier existe.
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
