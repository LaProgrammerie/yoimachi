package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	engine "github.com/yoimachi/engine"
)

// dockerPlan retourne un plan de composition Docker pour les tests.
func dockerPlan() *engine.CompositionPlan {
	return &engine.CompositionPlan{
		Workspace:   "local",
		Destination: "docker",
		Domain:      "app.local",
		Modules: []engine.PlannedModule{
			{
				Name:            "network",
				TerraformSource: "./modules/network/terraform/docker",
				Variables:       map[string]string{"name": "myapp"},
				DependsOn:       nil,
			},
			{
				Name:            "web-php",
				TerraformSource: "./modules/web-php/terraform/docker",
				Variables:       map[string]string{"name": "myapp", "domain": "app.local", "php_version": "8.3"},
				DependsOn:       []string{"network"},
			},
		},
		Providers: []engine.ProviderConfig{{
			Name:    "docker",
			Source:  "kreuzwerker/docker",
			Version: "~> 3.0",
		}},
		Env: map[string]string{"APP_ENV": "dev"},
	}
}

// awsPlan retourne un plan de composition AWS Lambda pour les tests.
func awsPlan() *engine.CompositionPlan {
	return &engine.CompositionPlan{
		Workspace:   "prod",
		Destination: "aws-lambda",
		Domain:      "app.example.com",
		Modules: []engine.PlannedModule{
			{
				Name:            "web-php",
				TerraformSource: "./modules/web-php/terraform/aws-lambda",
				Variables:       map[string]string{"name": "myapp", "entrypoint": "public/index.php"},
				DependsOn:       nil,
			},
		},
		Providers: []engine.ProviderConfig{{
			Name:    "aws",
			Source:  "hashicorp/aws",
			Version: "~> 5.0",
		}},
		Env: map[string]string{"APP_ENV": "prod", "AWS_REGION": "eu-west-1"},
	}
}

// emptyPlan retourne un plan minimal sans modules.
func emptyPlan() *engine.CompositionPlan {
	return &engine.CompositionPlan{
		Workspace:   "test",
		Destination: "docker",
		Domain:      "test.local",
		Modules:     nil,
		Providers:   nil,
		Env:         nil,
	}
}

func TestGenerateToBytes_ProducesExpectedFiles(t *testing.T) {
	plan := dockerPlan()
	files, err := GenerateToBytes(plan)
	if err != nil {
		t.Fatalf("GenerateToBytes a échoué : %v", err)
	}

	expectedFiles := []string{"main.tf", "versions.tf", "providers.tf", "variables.tf", "outputs.tf"}
	for _, name := range expectedFiles {
		if _, ok := files[name]; !ok {
			t.Errorf("fichier manquant : %s", name)
		}
	}
}

func TestGenerateToBytes_HeaderComment(t *testing.T) {
	plan := dockerPlan()
	files, err := GenerateToBytes(plan)
	if err != nil {
		t.Fatalf("GenerateToBytes a échoué : %v", err)
	}

	for name, content := range files {
		if !strings.HasPrefix(string(content), headerComment) {
			t.Errorf("le fichier %s ne commence pas par le commentaire d'en-tête", name)
		}
	}
}

func TestGenerateToBytes_DockerProvider(t *testing.T) {
	plan := dockerPlan()
	files, err := GenerateToBytes(plan)
	if err != nil {
		t.Fatalf("GenerateToBytes a échoué : %v", err)
	}

	providers := string(files["providers.tf"])
	if !strings.Contains(providers, `provider "docker"`) {
		t.Error("providers.tf ne contient pas le provider docker")
	}

	versions := string(files["versions.tf"])
	if !strings.Contains(versions, "kreuzwerker/docker") {
		t.Error("versions.tf ne contient pas la source kreuzwerker/docker")
	}
}

func TestGenerateToBytes_AWSProvider(t *testing.T) {
	plan := awsPlan()
	files, err := GenerateToBytes(plan)
	if err != nil {
		t.Fatalf("GenerateToBytes a échoué : %v", err)
	}

	providers := string(files["providers.tf"])
	if !strings.Contains(providers, `provider "aws"`) {
		t.Error("providers.tf ne contient pas le provider aws")
	}
	if !strings.Contains(providers, `region = "eu-west-1"`) {
		t.Error("providers.tf ne contient pas la région AWS configurée")
	}

	versions := string(files["versions.tf"])
	if !strings.Contains(versions, "hashicorp/aws") {
		t.Error("versions.tf ne contient pas la source hashicorp/aws")
	}
}

func TestGenerateToBytes_ModuleBlocks(t *testing.T) {
	plan := dockerPlan()
	files, err := GenerateToBytes(plan)
	if err != nil {
		t.Fatalf("GenerateToBytes a échoué : %v", err)
	}

	main := string(files["main.tf"])

	// Vérifier la présence des blocs module.
	if !strings.Contains(main, `module "network"`) {
		t.Error("main.tf ne contient pas le module network")
	}
	if !strings.Contains(main, `module "web-php"`) {
		t.Error("main.tf ne contient pas le module web-php")
	}

	// Vérifier la source Terraform.
	if !strings.Contains(main, `source = "./modules/network/terraform/docker"`) {
		t.Error("main.tf ne contient pas la source du module network")
	}

	// Vérifier depends_on.
	if !strings.Contains(main, "depends_on") {
		t.Error("main.tf ne contient pas depends_on pour web-php")
	}
	if !strings.Contains(main, "module.network") {
		t.Error("main.tf ne contient pas la référence module.network dans depends_on")
	}
}

func TestGenerateToBytes_VariablesPropagation(t *testing.T) {
	plan := dockerPlan()
	files, err := GenerateToBytes(plan)
	if err != nil {
		t.Fatalf("GenerateToBytes a échoué : %v", err)
	}

	main := string(files["main.tf"])

	// Vérifier que les variables du module web-php sont propagées.
	if !strings.Contains(main, `php_version = "8.3"`) {
		t.Error("main.tf ne contient pas la variable php_version")
	}
	if !strings.Contains(main, `domain = "app.local"`) {
		t.Error("main.tf ne contient pas la variable domain")
	}
}

func TestGenerateToBytes_Determinism(t *testing.T) {
	plan := dockerPlan()

	files1, err := GenerateToBytes(plan)
	if err != nil {
		t.Fatalf("première génération a échoué : %v", err)
	}

	files2, err := GenerateToBytes(plan)
	if err != nil {
		t.Fatalf("deuxième génération a échoué : %v", err)
	}

	// Vérifier que les deux générations produisent des résultats identiques.
	if len(files1) != len(files2) {
		t.Fatalf("nombre de fichiers différent : %d vs %d", len(files1), len(files2))
	}

	for name, content1 := range files1 {
		content2, ok := files2[name]
		if !ok {
			t.Errorf("fichier %s absent de la deuxième génération", name)
			continue
		}
		if string(content1) != string(content2) {
			t.Errorf("fichier %s diffère entre les deux générations", name)
		}
	}
}

func TestGenerateToBytes_EmptyPlan(t *testing.T) {
	plan := emptyPlan()
	files, err := GenerateToBytes(plan)
	if err != nil {
		t.Fatalf("GenerateToBytes a échoué : %v", err)
	}

	// Même un plan vide doit produire les 5 fichiers.
	expectedFiles := []string{"main.tf", "versions.tf", "providers.tf", "variables.tf", "outputs.tf"}
	for _, name := range expectedFiles {
		if _, ok := files[name]; !ok {
			t.Errorf("fichier manquant : %s", name)
		}
	}

	// Chaque fichier doit commencer par le header.
	for name, content := range files {
		if !strings.HasPrefix(string(content), headerComment) {
			t.Errorf("le fichier %s ne commence pas par le commentaire d'en-tête", name)
		}
	}
}

func TestGenerate_WritesFilesToDisk(t *testing.T) {
	plan := dockerPlan()
	outputDir := t.TempDir()

	err := Generate(plan, outputDir)
	if err != nil {
		t.Fatalf("Generate a échoué : %v", err)
	}

	// Vérifier que les fichiers existent.
	expectedFiles := []string{"main.tf", "versions.tf", "providers.tf", "variables.tf", "outputs.tf"}
	for _, name := range expectedFiles {
		path := filepath.Join(outputDir, name)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("fichier manquant sur disque : %s", name)
		}
	}

	// Vérifier que le répertoire modules/ existe.
	modulesDir := filepath.Join(outputDir, "modules")
	info, err := os.Stat(modulesDir)
	if os.IsNotExist(err) {
		t.Error("répertoire modules/ manquant")
	} else if !info.IsDir() {
		t.Error("modules/ n'est pas un répertoire")
	}
}

func TestGenerate_FileContentMatchesGenerateToBytes(t *testing.T) {
	plan := dockerPlan()
	outputDir := t.TempDir()

	// Générer sur disque.
	err := Generate(plan, outputDir)
	if err != nil {
		t.Fatalf("Generate a échoué : %v", err)
	}

	// Générer en mémoire.
	files, err := GenerateToBytes(plan)
	if err != nil {
		t.Fatalf("GenerateToBytes a échoué : %v", err)
	}

	// Comparer le contenu.
	for name, expected := range files {
		path := filepath.Join(outputDir, name)
		actual, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("lecture du fichier %s : %v", name, err)
			continue
		}
		if string(actual) != string(expected) {
			t.Errorf("contenu du fichier %s diffère entre disque et mémoire", name)
		}
	}
}

func TestGenerateToBytes_OutputsContainModules(t *testing.T) {
	plan := dockerPlan()
	files, err := GenerateToBytes(plan)
	if err != nil {
		t.Fatalf("GenerateToBytes a échoué : %v", err)
	}

	outputs := string(files["outputs.tf"])
	for _, m := range plan.Modules {
		if !strings.Contains(outputs, fmt.Sprintf(`output "%s"`, m.Name)) {
			t.Errorf("outputs.tf ne contient pas l'output pour le module %s", m.Name)
		}
	}
}

func TestGenerateToBytes_VersionsContainsRequiredVersion(t *testing.T) {
	plan := dockerPlan()
	files, err := GenerateToBytes(plan)
	if err != nil {
		t.Fatalf("GenerateToBytes a échoué : %v", err)
	}

	versions := string(files["versions.tf"])
	if !strings.Contains(versions, `required_version = ">= 1.0"`) {
		t.Error("versions.tf ne contient pas required_version")
	}
}

func TestGenerateToBytes_VariablesContainWorkspaceAndDomain(t *testing.T) {
	plan := dockerPlan()
	files, err := GenerateToBytes(plan)
	if err != nil {
		t.Fatalf("GenerateToBytes a échoué : %v", err)
	}

	variables := string(files["variables.tf"])
	if !strings.Contains(variables, `variable "workspace"`) {
		t.Error("variables.tf ne contient pas la variable workspace")
	}
	if !strings.Contains(variables, `variable "domain"`) {
		t.Error("variables.tf ne contient pas la variable domain")
	}
}
