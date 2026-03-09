package runner

import (
	"os/exec"
	"strings"
	"testing"

	engine "github.com/yoimachi/engine"
)

// TestDetectBinary vérifie que detectBinary retourne un binaire valide
// ou une erreur structurée si aucun n'est disponible.
func TestDetectBinary(t *testing.T) {
	binary, err := detectBinary()

	// Sur un système de CI, terraform ou tofu peut ne pas être installé.
	// On vérifie la cohérence du résultat dans les deux cas.
	if err != nil {
		// Vérifier que l'erreur est bien une YoimachiError
		yErr, ok := err.(*engine.YoimachiError)
		if !ok {
			t.Fatalf("erreur attendue de type *YoimachiError, obtenu %T", err)
		}
		if yErr.Phase != "execution" {
			t.Errorf("phase attendue 'execution', obtenu '%s'", yErr.Phase)
		}
		if yErr.Code != "BINARY_NOT_FOUND" {
			t.Errorf("code attendu 'BINARY_NOT_FOUND', obtenu '%s'", yErr.Code)
		}
		if yErr.Hint == "" {
			t.Error("le hint ne devrait pas être vide")
		}
	} else {
		// Vérifier que le binaire détecté est bien terraform ou tofu
		if !strings.HasSuffix(binary, "terraform") && !strings.HasSuffix(binary, "tofu") {
			t.Errorf("binaire attendu 'terraform' ou 'tofu', obtenu '%s'", binary)
		}
	}
}

// TestDetectBinaryPrefersTofu vérifie que tofu est préféré à terraform
// quand les deux sont disponibles.
func TestDetectBinaryPrefersTofu(t *testing.T) {
	// Ce test ne peut vérifier la préférence que si tofu est installé
	tofuPath, tofuErr := exec.LookPath("tofu")
	_, tfErr := exec.LookPath("terraform")

	if tofuErr != nil || tfErr != nil {
		t.Skip("les deux binaires (tofu et terraform) ne sont pas disponibles")
	}

	binary, err := detectBinary()
	if err != nil {
		t.Fatalf("erreur inattendue: %v", err)
	}
	if binary != tofuPath {
		t.Errorf("tofu devrait être préféré, obtenu '%s'", binary)
	}
}

// TestNewRunnerWithInvalidDir vérifie que NewRunner fonctionne
// même avec un répertoire qui n'existe pas encore (la validation
// se fait à l'exécution des commandes).
func TestNewRunnerWithValidBinary(t *testing.T) {
	runner, err := NewRunner("/tmp/test-workdir")
	if err != nil {
		// Si aucun binaire n'est disponible, c'est attendu
		yErr, ok := err.(*engine.YoimachiError)
		if !ok {
			t.Fatalf("erreur attendue de type *YoimachiError, obtenu %T", err)
		}
		if yErr.Code != "BINARY_NOT_FOUND" {
			t.Fatalf("erreur inattendue: %v", err)
		}
		t.Skip("aucun binaire terraform/tofu disponible")
	}

	if runner.WorkDir != "/tmp/test-workdir" {
		t.Errorf("WorkDir attendu '/tmp/test-workdir', obtenu '%s'", runner.WorkDir)
	}
	if runner.Binary == "" {
		t.Error("Binary ne devrait pas être vide")
	}
}

// TestFormatError vérifie le formatage des erreurs Terraform.
func TestFormatError(t *testing.T) {
	r := &Runner{
		Binary:  "terraform",
		WorkDir: "/tmp/test",
	}

	tests := []struct {
		name       string
		subcommand string
		stderr     string
		wantPhase  string
		wantCode   string
	}{
		{
			name:       "erreur init avec stderr",
			subcommand: "init",
			stderr:     "Error: Failed to install provider\n\nCould not find provider hashicorp/aws",
			wantPhase:  "execution",
			wantCode:   "TERRAFORM_ERROR",
		},
		{
			name:       "erreur plan sans stderr",
			subcommand: "plan",
			stderr:     "",
			wantPhase:  "execution",
			wantCode:   "TERRAFORM_ERROR",
		},
		{
			name:       "erreur apply avec stderr multiligne",
			subcommand: "apply",
			stderr:     "Error: creating resource\n\nline 1\nline 2\nline 3\nline 4\nline 5\nline 6\nline 7",
			wantPhase:  "execution",
			wantCode:   "TERRAFORM_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := r.formatError(tt.subcommand, tt.stderr, nil)

			if err.Phase != tt.wantPhase {
				t.Errorf("phase attendue '%s', obtenu '%s'", tt.wantPhase, err.Phase)
			}
			if err.Code != tt.wantCode {
				t.Errorf("code attendu '%s', obtenu '%s'", tt.wantCode, err.Code)
			}
			if err.File != r.WorkDir {
				t.Errorf("file attendu '%s', obtenu '%s'", r.WorkDir, err.File)
			}
			if err.Hint == "" {
				t.Error("le hint ne devrait pas être vide")
			}
			// Vérifier que le message contient la sous-commande
			if !strings.Contains(err.Message, tt.subcommand) {
				t.Errorf("le message devrait contenir '%s', obtenu '%s'", tt.subcommand, err.Message)
			}
		})
	}
}

// TestFormatErrorTruncatesStderr vérifie que les erreurs longues
// sont tronquées à 5 lignes maximum.
func TestFormatErrorTruncatesStderr(t *testing.T) {
	r := &Runner{
		Binary:  "terraform",
		WorkDir: "/tmp/test",
	}

	// Générer un stderr avec beaucoup de lignes
	var lines []string
	for i := 0; i < 20; i++ {
		lines = append(lines, "erreur ligne "+string(rune('A'+i)))
	}
	longStderr := strings.Join(lines, "\n")

	err := r.formatError("plan", longStderr, nil)

	// Compter les séparateurs "; " dans le message — max 4 (= 5 lignes)
	parts := strings.Split(err.Message, "; ")
	// Le message commence par "la commande ... a échoué: " puis les lignes
	// Donc on cherche après le ":"
	colonIdx := strings.Index(err.Message, ": ")
	if colonIdx >= 0 {
		detail := err.Message[colonIdx+2:]
		detailParts := strings.Split(detail, "; ")
		if len(detailParts) > 5 {
			t.Errorf("le message devrait contenir au plus 5 lignes de détail, obtenu %d: %v", len(detailParts), parts)
		}
	}
}

// TestFilterNonEmpty vérifie le filtrage des lignes vides.
func TestFilterNonEmpty(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  int
	}{
		{
			name:  "lignes vides filtrées",
			input: []string{"", "  ", "erreur", "", "détail"},
			want:  2,
		},
		{
			name:  "toutes vides",
			input: []string{"", "  ", "   "},
			want:  0,
		},
		{
			name:  "max 5 lignes",
			input: []string{"a", "b", "c", "d", "e", "f", "g"},
			want:  5,
		},
		{
			name:  "aucune ligne",
			input: []string{},
			want:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filterNonEmpty(tt.input)
			if len(result) != tt.want {
				t.Errorf("attendu %d lignes, obtenu %d: %v", tt.want, len(result), result)
			}
		})
	}
}

// TestRunnerCommandConstruction vérifie que les méthodes construisent
// les bonnes commandes (sans les exécuter réellement).
func TestRunnerCommandConstruction(t *testing.T) {
	// On crée un Runner avec un binaire fictif pour tester la construction
	r := &Runner{
		Binary:  "echo", // utilise echo comme binaire pour capturer les args
		WorkDir: t.TempDir(),
	}

	tests := []struct {
		name     string
		method   func() (*CommandResult, error)
		wantArgs string // ce que echo devrait afficher
	}{
		{
			name:     "Init",
			method:   r.Init,
			wantArgs: "init",
		},
		{
			name:     "Plan",
			method:   r.Plan,
			wantArgs: "plan",
		},
		{
			name:     "Apply",
			method:   r.Apply,
			wantArgs: "apply -auto-approve",
		},
		{
			name:     "Destroy",
			method:   r.Destroy,
			wantArgs: "destroy -auto-approve",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.method()
			if err != nil {
				t.Fatalf("erreur inattendue: %v", err)
			}
			// echo affiche les arguments sur stdout
			got := strings.TrimSpace(result.Stdout)
			if got != tt.wantArgs {
				t.Errorf("arguments attendus '%s', obtenu '%s'", tt.wantArgs, got)
			}
		})
	}
}

// TestRunnerCommandFailure vérifie que les erreurs de commande
// sont correctement capturées et formatées.
func TestRunnerCommandFailure(t *testing.T) {
	r := &Runner{
		Binary:  "false", // commande qui échoue toujours
		WorkDir: t.TempDir(),
	}

	result, err := r.Init()
	if err == nil {
		t.Fatal("une erreur était attendue")
	}

	// Vérifier que le résultat est quand même retourné
	if result == nil {
		t.Fatal("le résultat ne devrait pas être nil même en cas d'erreur")
	}

	// Vérifier que l'erreur est une YoimachiError
	yErr, ok := err.(*engine.YoimachiError)
	if !ok {
		t.Fatalf("erreur attendue de type *YoimachiError, obtenu %T", err)
	}
	if yErr.Phase != "execution" {
		t.Errorf("phase attendue 'execution', obtenu '%s'", yErr.Phase)
	}
	if yErr.Code != "TERRAFORM_ERROR" {
		t.Errorf("code attendu 'TERRAFORM_ERROR', obtenu '%s'", yErr.Code)
	}
}
