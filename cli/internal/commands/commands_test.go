// Package commands — tests unitaires pour les commandes secondaires.
package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNewCommand_CreatesProjectDirectory vérifie que NewCommand crée le répertoire
// et le fichier yoimachi.yaml avec une configuration v2 par défaut.
func TestNewCommand_CreatesProjectDirectory(t *testing.T) {
	// Créer un répertoire temporaire pour le test
	tmpDir := t.TempDir()

	// Créer un répertoire templates/symfony factice
	tmplDir := filepath.Join(tmpDir, "templates", "symfony")
	if err := os.MkdirAll(tmplDir, 0o755); err != nil {
		t.Fatalf("impossible de créer le répertoire template : %v", err)
	}

	// Sauvegarder et restaurer le répertoire de travail
	origDir, _ := os.Getwd()
	defer os.Chdir(origDir)
	os.Chdir(tmpDir)

	ctx := &Context{
		Args: []string{"mon-projet"},
	}

	err := NewCommand(ctx)
	if err != nil {
		t.Fatalf("NewCommand a échoué : %v", err)
	}

	// Vérifier que le répertoire projet existe
	projectDir := filepath.Join(tmpDir, "mon-projet")
	if _, err := os.Stat(projectDir); os.IsNotExist(err) {
		t.Fatalf("le répertoire projet n'a pas été créé")
	}

	// Vérifier que le fichier yoimachi.yaml existe
	configPath := filepath.Join(projectDir, "yoimachi.yaml")
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("impossible de lire yoimachi.yaml : %v", err)
	}

	// Vérifier le contenu de base
	content := string(data)
	if !strings.Contains(content, "version: 2") {
		t.Errorf("le fichier devrait contenir 'version: 2', contenu : %s", content)
	}
	if !strings.Contains(content, "destination: docker") {
		t.Errorf("le fichier devrait contenir 'destination: docker'")
	}
}

// TestNewCommand_NoArgs vérifie que NewCommand retourne une erreur sans arguments.
func TestNewCommand_NoArgs(t *testing.T) {
	ctx := &Context{Args: []string{}}
	err := NewCommand(ctx)
	if err == nil {
		t.Fatal("NewCommand devrait échouer sans arguments")
	}
	if !strings.Contains(err.Error(), "usage") {
		t.Errorf("le message d'erreur devrait contenir 'usage', obtenu : %s", err.Error())
	}
}

// TestNewCommand_DirectoryAlreadyExists vérifie que NewCommand échoue si le répertoire existe.
func TestNewCommand_DirectoryAlreadyExists(t *testing.T) {
	tmpDir := t.TempDir()

	// Créer un répertoire templates/symfony factice
	tmplDir := filepath.Join(tmpDir, "templates", "symfony")
	if err := os.MkdirAll(tmplDir, 0o755); err != nil {
		t.Fatalf("impossible de créer le répertoire template : %v", err)
	}

	// Créer le répertoire projet à l'avance
	projectDir := filepath.Join(tmpDir, "mon-projet")
	os.MkdirAll(projectDir, 0o755)

	origDir, _ := os.Getwd()
	defer os.Chdir(origDir)
	os.Chdir(tmpDir)

	ctx := &Context{Args: []string{"mon-projet"}}
	err := NewCommand(ctx)
	if err == nil {
		t.Fatal("NewCommand devrait échouer si le répertoire existe déjà")
	}
	if !strings.Contains(err.Error(), "existe déjà") {
		t.Errorf("le message d'erreur devrait mentionner 'existe déjà', obtenu : %s", err.Error())
	}
}

// TestNewCommand_WithTemplateConfig vérifie que NewCommand copie le yoimachi.yaml du template.
func TestNewCommand_WithTemplateConfig(t *testing.T) {
	tmpDir := t.TempDir()

	// Créer un template avec un yoimachi.yaml personnalisé
	tmplDir := filepath.Join(tmpDir, "templates", "symfony")
	os.MkdirAll(tmplDir, 0o755)
	templateContent := "version: 2\nworkspaces:\n  local:\n    destination: docker\n"
	os.WriteFile(filepath.Join(tmplDir, "yoimachi.yaml"), []byte(templateContent), 0o644)

	origDir, _ := os.Getwd()
	defer os.Chdir(origDir)
	os.Chdir(tmpDir)

	ctx := &Context{Args: []string{"test-project", "symfony"}}
	err := NewCommand(ctx)
	if err != nil {
		t.Fatalf("NewCommand a échoué : %v", err)
	}

	// Vérifier que le contenu du template a été copié
	data, _ := os.ReadFile(filepath.Join(tmpDir, "test-project", "yoimachi.yaml"))
	if string(data) != templateContent {
		t.Errorf("le contenu devrait correspondre au template, obtenu : %s", string(data))
	}
}

// TestMigrateCommand_V1ToV2 vérifie que MigrateCommand convertit un fichier V1 en V2.
func TestMigrateCommand_V1ToV2(t *testing.T) {
	tmpDir := t.TempDir()

	// Créer un fichier V1 minimal
	v1Content := `default:
  provider: docker
  domain: app.local
  modules:
    function-php:
      name: myapp
`
	v1Path := filepath.Join(tmpDir, "config.yaml")
	os.WriteFile(v1Path, []byte(v1Content), 0o644)

	outputPath := filepath.Join(tmpDir, "output.yaml")

	ctx := &Context{
		Args: []string{v1Path, "--output", outputPath},
	}

	err := MigrateCommand(ctx)
	if err != nil {
		t.Fatalf("MigrateCommand a échoué : %v", err)
	}

	// Vérifier que le fichier de sortie existe et contient version: 2
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("impossible de lire le fichier de sortie : %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "version: 2") {
		t.Errorf("le fichier de sortie devrait contenir 'version: 2', contenu : %s", content)
	}
}

// TestDoctorCommand_Runs vérifie que DoctorCommand s'exécute sans erreur.
func TestDoctorCommand_Runs(t *testing.T) {
	ctx := &Context{}
	// DoctorCommand ne devrait jamais retourner d'erreur, même si des prérequis manquent
	err := DoctorCommand(ctx)
	if err != nil {
		t.Fatalf("DoctorCommand a échoué : %v", err)
	}
}

// TestGenerateDefaultConfig vérifie que la configuration par défaut est valide.
func TestGenerateDefaultConfig(t *testing.T) {
	config := generateDefaultConfig("test-app", "symfony")

	if !strings.Contains(config, "version: 2") {
		t.Error("la config devrait contenir 'version: 2'")
	}
	if !strings.Contains(config, "test-app.local") {
		t.Error("la config devrait contenir le domaine basé sur le nom du projet")
	}
	if !strings.Contains(config, "type: symfony") {
		t.Error("la config devrait contenir le type de template")
	}
}

// TestCheckTerraformOrTofu vérifie que la vérification Terraform/OpenTofu fonctionne.
func TestCheckTerraformOrTofu(t *testing.T) {
	result := checkTerraformOrTofu()
	// Le résultat dépend de l'environnement, mais ne devrait pas paniquer
	if result.Name != "Terraform/OpenTofu" {
		t.Errorf("le nom devrait être 'Terraform/OpenTofu', obtenu : %s", result.Name)
	}
	if !result.OK && result.Hint == "" {
		t.Error("si le prérequis est absent, un hint devrait être fourni")
	}
}

// TestCheckDocker vérifie que la vérification Docker fonctionne.
func TestCheckDocker(t *testing.T) {
	result := checkDocker()
	if result.Name != "Docker" {
		t.Errorf("le nom devrait être 'Docker', obtenu : %s", result.Name)
	}
	if !result.OK && result.Hint == "" {
		t.Error("si Docker est absent, un hint devrait être fourni")
	}
}

// TestParseContainerNames vérifie le parsing des noms de conteneurs.
func TestParseContainerNames(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"vide", "", 0},
		{"un conteneur", "web-1\n", 1},
		{"plusieurs conteneurs", "web-1\ndb-1\nredis-1\n", 3},
		{"lignes vides", "web-1\n\ndb-1\n\n", 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			names := parseContainerNames(tt.input)
			if len(names) != tt.expected {
				t.Errorf("attendu %d conteneurs, obtenu %d : %v", tt.expected, len(names), names)
			}
		})
	}
}

// TestSplitLines vérifie le découpage en lignes.
func TestSplitLines(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{"vide", "", nil},
		{"une ligne", "hello", []string{"hello"}},
		{"deux lignes", "hello\nworld", []string{"hello", "world"}},
		{"avec retour chariot", "hello\r\nworld\r\n", []string{"hello", "world"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := splitLines(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("attendu %d lignes, obtenu %d : %v", len(tt.expected), len(result), result)
				return
			}
			for i, line := range result {
				if line != tt.expected[i] {
					t.Errorf("ligne %d : attendu %q, obtenu %q", i, tt.expected[i], line)
				}
			}
		})
	}
}

// TestListAvailableTemplates vérifie le listing des templates.
func TestListAvailableTemplates(t *testing.T) {
	tmpDir := t.TempDir()

	// Créer des répertoires templates
	os.MkdirAll(filepath.Join(tmpDir, "templates", "symfony"), 0o755)
	os.MkdirAll(filepath.Join(tmpDir, "templates", "laravel"), 0o755)
	// Créer un fichier (ne devrait pas être listé)
	os.WriteFile(filepath.Join(tmpDir, "templates", "README.md"), []byte("test"), 0o644)

	origDir, _ := os.Getwd()
	defer os.Chdir(origDir)
	os.Chdir(tmpDir)

	templates, err := listAvailableTemplates()
	if err != nil {
		t.Fatalf("listAvailableTemplates a échoué : %v", err)
	}

	if len(templates) != 2 {
		t.Errorf("attendu 2 templates, obtenu %d : %v", len(templates), templates)
	}
}
