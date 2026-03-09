package runner

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"

	engine "github.com/yoimachi/engine"
)

// CommandResult contient la sortie capturée d'une commande Terraform/OpenTofu.
type CommandResult struct {
	Stdout string // sortie standard
	Stderr string // sortie d'erreur
}

// Runner encapsule l'invocation de terraform ou tofu.
type Runner struct {
	Binary  string // chemin vers le binaire détecté ("terraform" ou "tofu")
	WorkDir string // répertoire de travail contenant les fichiers .tf
}

// detectBinary recherche tofu puis terraform sur le système.
// Préfère tofu si les deux sont disponibles.
func detectBinary() (string, error) {
	// Préférer tofu à terraform
	if path, err := exec.LookPath("tofu"); err == nil {
		return path, nil
	}
	if path, err := exec.LookPath("terraform"); err == nil {
		return path, nil
	}
	return "", &engine.YoimachiError{
		Phase:   "execution",
		Code:    "BINARY_NOT_FOUND",
		Message: "ni terraform ni tofu n'ont été trouvés sur le système",
		Hint:    "installez Terraform (https://terraform.io) ou OpenTofu (https://opentofu.org)",
	}
}

// NewRunner crée un Runner en détectant automatiquement le binaire disponible.
func NewRunner(workDir string) (*Runner, error) {
	binary, err := detectBinary()
	if err != nil {
		return nil, err
	}
	return &Runner{
		Binary:  binary,
		WorkDir: workDir,
	}, nil
}

// runCommand exécute une sous-commande terraform/tofu et capture la sortie.
func (r *Runner) runCommand(args ...string) (*CommandResult, error) {
	cmd := exec.Command(r.Binary, args...)
	cmd.Dir = r.WorkDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	result := &CommandResult{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	if err != nil {
		return result, r.formatError(args[0], result.Stderr, err)
	}

	return result, nil
}

// formatError transforme une erreur d'exécution en YoimachiError structurée.
func (r *Runner) formatError(subcommand string, stderr string, originalErr error) *engine.YoimachiError {
	// Extraire un message lisible depuis la sortie stderr
	message := fmt.Sprintf("la commande '%s %s' a échoué", r.Binary, subcommand)
	if stderr != "" {
		// Prendre les premières lignes non vides de stderr comme détail
		lines := strings.Split(strings.TrimSpace(stderr), "\n")
		detail := filterNonEmpty(lines)
		if len(detail) > 0 {
			message = fmt.Sprintf("%s: %s", message, strings.Join(detail, "; "))
		}
	}

	return &engine.YoimachiError{
		Phase:   "execution",
		Code:    "TERRAFORM_ERROR",
		File:    r.WorkDir,
		Message: message,
		Hint:    fmt.Sprintf("vérifiez la sortie de '%s %s' pour plus de détails", r.Binary, subcommand),
	}
}

// filterNonEmpty retourne les lignes non vides (max 5 lignes pour la lisibilité).
func filterNonEmpty(lines []string) []string {
	const maxLines = 5
	var result []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			result = append(result, trimmed)
			if len(result) >= maxLines {
				break
			}
		}
	}
	return result
}

// Init exécute 'terraform/tofu init' dans le répertoire de travail.
func (r *Runner) Init() (*CommandResult, error) {
	return r.runCommand("init")
}

// Plan exécute 'terraform/tofu plan' et retourne la sortie.
func (r *Runner) Plan() (*CommandResult, error) {
	return r.runCommand("plan")
}

// Apply exécute 'terraform/tofu apply' avec auto-approve.
func (r *Runner) Apply() (*CommandResult, error) {
	return r.runCommand("apply", "-auto-approve")
}

// Destroy exécute 'terraform/tofu destroy' avec auto-approve.
func (r *Runner) Destroy() (*CommandResult, error) {
	return r.runCommand("destroy", "-auto-approve")
}

// Show exécute 'terraform/tofu show' et retourne l'état courant de l'infrastructure.
func (r *Runner) Show() (*CommandResult, error) {
	return r.runCommand("show")
}
