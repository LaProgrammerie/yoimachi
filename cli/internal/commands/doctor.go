// Package commands — commande doctor du CLI Yoimachi.
// Vérifie les prérequis système et affiche un rapport de diagnostic.
package commands

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// checkResult représente le résultat d'une vérification de prérequis.
type checkResult struct {
	Name    string // nom du prérequis
	OK      bool   // true si le prérequis est satisfait
	Version string // version détectée (vide si absent)
	Hint    string // instructions d'installation si absent
}

// DoctorCommand vérifie les prérequis système (Terraform/OpenTofu, Docker,
// credentials cloud) et affiche un rapport de diagnostic.
// Exigences : 8.4, 15.4
func DoctorCommand(ctx *Context) error {
	fmt.Printf("Yoimachi Doctor — vérification des prérequis système\n\n")

	checks := []checkResult{
		checkTerraformOrTofu(),
		checkDocker(),
		checkAWSCredentials(),
	}

	// Afficher le rapport
	allOK := true
	for _, c := range checks {
		if c.OK {
			fmt.Printf("  ✓ %s", c.Name)
			if c.Version != "" {
				fmt.Printf(" (%s)", c.Version)
			}
			fmt.Println()
		} else {
			fmt.Printf("  ✗ %s\n", c.Name)
			if c.Hint != "" {
				fmt.Printf("    → %s\n", c.Hint)
			}
			allOK = false
		}
	}

	fmt.Println()
	if allOK {
		fmt.Printf("✓ Tous les prérequis sont satisfaits\n")
	} else {
		fmt.Printf("⚠ Certains prérequis sont manquants\n")
	}

	return nil
}

// checkTerraformOrTofu vérifie si Terraform ou OpenTofu est installé.
func checkTerraformOrTofu() checkResult {
	// Vérifier tofu en premier (préféré)
	if path, err := exec.LookPath("tofu"); err == nil {
		version := getBinaryVersion(path, "version")
		return checkResult{
			Name:    "Terraform/OpenTofu",
			OK:      true,
			Version: "tofu " + version,
		}
	}

	// Vérifier terraform
	if path, err := exec.LookPath("terraform"); err == nil {
		version := getBinaryVersion(path, "version")
		return checkResult{
			Name:    "Terraform/OpenTofu",
			OK:      true,
			Version: "terraform " + version,
		}
	}

	return checkResult{
		Name: "Terraform/OpenTofu",
		OK:   false,
		Hint: "installez Terraform (https://terraform.io) ou OpenTofu (https://opentofu.org)",
	}
}

// checkDocker vérifie si Docker est installé et accessible.
func checkDocker() checkResult {
	path, err := exec.LookPath("docker")
	if err != nil {
		return checkResult{
			Name: "Docker",
			OK:   false,
			Hint: "installez Docker (https://docs.docker.com/get-docker/)",
		}
	}

	version := getBinaryVersion(path, "version", "--format", "{{.Server.Version}}")
	if version == "" {
		// Fallback : essayer sans format
		version = getBinaryVersion(path, "version")
	}

	return checkResult{
		Name:    "Docker",
		OK:      true,
		Version: version,
	}
}

// checkAWSCredentials vérifie si les credentials AWS sont configurés.
func checkAWSCredentials() checkResult {
	// Vérifier les variables d'environnement AWS
	accessKey := os.Getenv("AWS_ACCESS_KEY_ID")
	profile := os.Getenv("AWS_PROFILE")
	configFile := os.Getenv("AWS_CONFIG_FILE")

	if accessKey != "" {
		return checkResult{
			Name:    "AWS Credentials",
			OK:      true,
			Version: "via AWS_ACCESS_KEY_ID",
		}
	}

	if profile != "" {
		return checkResult{
			Name:    "AWS Credentials",
			OK:      true,
			Version: fmt.Sprintf("profil %q", profile),
		}
	}

	if configFile != "" {
		return checkResult{
			Name:    "AWS Credentials",
			OK:      true,
			Version: "via AWS_CONFIG_FILE",
		}
	}

	// Vérifier le fichier ~/.aws/credentials
	home, err := os.UserHomeDir()
	if err == nil {
		credPath := home + "/.aws/credentials"
		if _, err := os.Stat(credPath); err == nil {
			return checkResult{
				Name:    "AWS Credentials",
				OK:      true,
				Version: "via ~/.aws/credentials",
			}
		}
	}

	return checkResult{
		Name: "AWS Credentials",
		OK:   false,
		Hint: "configurez vos credentials AWS (aws configure) ou définissez AWS_ACCESS_KEY_ID/AWS_SECRET_ACCESS_KEY",
	}
}

// getBinaryVersion exécute un binaire avec les arguments donnés et retourne
// la première ligne de sortie (version).
func getBinaryVersion(binary string, args ...string) string {
	cmd := exec.Command(binary, args...)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	// Prendre la première ligne non vide
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			return trimmed
		}
	}
	return ""
}
