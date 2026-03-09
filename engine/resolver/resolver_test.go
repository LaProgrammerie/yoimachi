package resolver

import (
	"testing"

	engine "github.com/yoimachi/engine"
	"github.com/yoimachi/engine/catalog"
)

// buildTestCatalog creates a minimal catalog for testing.
func buildTestCatalog() *catalog.Catalog {
	return &catalog.Catalog{
		Stacks: map[string]*engine.StackManifest{
			"symfony-web": {
				Name:                  "symfony-web",
				Kind:                  "stack",
				Description:           "Symfony web application",
				SupportedDestinations: []string{"docker", "aws-lambda"},
				BaseModules:           []string{"network", "web-php"},
				OptionalServices: map[string]engine.OptionalServiceDef{
					"postgres": {Module: "postgres"},
					"redis":    {Module: "redis"},
				},
			},
			"php-api-lambda": {
				Name:                  "php-api-lambda",
				Kind:                  "stack",
				Description:           "PHP API Lambda",
				SupportedDestinations: []string{"aws-lambda"},
				BaseModules:           []string{"web-php"},
				OptionalServices: map[string]engine.OptionalServiceDef{
					"postgres": {Module: "postgres"},
				},
			},
		},
		Modules: map[string]*engine.ModuleManifest{
			"network": {
				Name:     "network",
				Kind:     "module",
				Provides: []string{"network"},
				SupportedDestinations: map[string]engine.DestinationSource{
					"docker": {TerraformSource: "./terraform/docker"},
				},
			},
			"web-php": {
				Name:     "web-php",
				Kind:     "module",
				Requires: []string{"network"},
				Provides: []string{"http_endpoint"},
				SupportedDestinations: map[string]engine.DestinationSource{
					"docker":     {TerraformSource: "./terraform/docker"},
					"aws-lambda": {TerraformSource: "./terraform/aws-lambda"},
				},
			},
			"traefik": {
				Name:     "traefik",
				Kind:     "module",
				Requires: []string{"network"},
				Provides: []string{"reverse_proxy"},
				SupportedDestinations: map[string]engine.DestinationSource{
					"docker": {TerraformSource: "./terraform/docker"},
				},
			},
			"postgres": {
				Name:     "postgres",
				Kind:     "module",
				Provides: []string{"database"},
				SupportedDestinations: map[string]engine.DestinationSource{
					"docker": {TerraformSource: "./terraform/docker"},
					"aws":    {TerraformSource: "./terraform/aws"},
				},
			},
			"redis": {
				Name:     "redis",
				Kind:     "module",
				Provides: []string{"cache"},
				SupportedDestinations: map[string]engine.DestinationSource{
					"docker": {TerraformSource: "./terraform/docker"},
					"aws":    {TerraformSource: "./terraform/aws"},
				},
			},
		},
	}
}

func TestResolveStack_SymfonyBaseModules(t *testing.T) {
	cat := buildTestCatalog()
	ws := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		App:         engine.AppConfig{Type: "symfony"},
		Services:    map[string]*engine.ServiceConfig{},
	}

	resolved, err := ResolveStack(cat, ws)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resolved.StackName != "symfony-web" {
		t.Errorf("expected stack name 'symfony-web', got %q", resolved.StackName)
	}

	// Should have exactly the base modules: network, web-php
	expected := []string{"network", "web-php"}
	if len(resolved.Modules) != len(expected) {
		t.Fatalf("expected %d modules, got %d: %v", len(expected), len(resolved.Modules), resolved.Modules)
	}
	for i, mod := range expected {
		if resolved.Modules[i] != mod {
			t.Errorf("module[%d]: expected %q, got %q", i, mod, resolved.Modules[i])
		}
	}
}

func TestResolveStack_WithEnabledServices(t *testing.T) {
	cat := buildTestCatalog()
	ws := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		App:         engine.AppConfig{Type: "symfony"},
		Services: map[string]*engine.ServiceConfig{
			"postgres": {Enabled: true},
			"redis":    {Enabled: true},
		},
	}

	resolved, err := ResolveStack(cat, ws)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have base modules + postgres + redis (sorted)
	expected := []string{"network", "web-php", "postgres", "redis"}
	if len(resolved.Modules) != len(expected) {
		t.Fatalf("expected %d modules, got %d: %v", len(expected), len(resolved.Modules), resolved.Modules)
	}
	for i, mod := range expected {
		if resolved.Modules[i] != mod {
			t.Errorf("module[%d]: expected %q, got %q", i, mod, resolved.Modules[i])
		}
	}
}

func TestResolveStack_DisabledServiceExcluded(t *testing.T) {
	cat := buildTestCatalog()
	ws := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		App:         engine.AppConfig{Type: "symfony"},
		Services: map[string]*engine.ServiceConfig{
			"postgres": {Enabled: false},
			"redis":    {Enabled: true},
		},
	}

	resolved, err := ResolveStack(cat, ws)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have base modules + redis only (postgres disabled)
	expected := []string{"network", "web-php", "redis"}
	if len(resolved.Modules) != len(expected) {
		t.Fatalf("expected %d modules, got %d: %v", len(expected), len(resolved.Modules), resolved.Modules)
	}
	for i, mod := range expected {
		if resolved.Modules[i] != mod {
			t.Errorf("module[%d]: expected %q, got %q", i, mod, resolved.Modules[i])
		}
	}
}

func TestResolveStack_UnknownAppType(t *testing.T) {
	cat := buildTestCatalog()
	ws := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		App:         engine.AppConfig{Type: "django"},
	}

	_, err := ResolveStack(cat, ws)
	if err == nil {
		t.Fatal("expected error for unknown app type")
	}

	// Error should mention available types
	errMsg := err.Error()
	if !contains(errMsg, "django") {
		t.Errorf("error should mention the unknown type 'django': %s", errMsg)
	}
	if !contains(errMsg, "symfony") {
		t.Errorf("error should list available types: %s", errMsg)
	}
}

func TestResolveStack_PhpApi(t *testing.T) {
	cat := buildTestCatalog()
	ws := &engine.NormalizedWorkspace{
		Name:        "prod",
		Destination: "aws-lambda",
		App:         engine.AppConfig{Type: "php-api"},
		Services:    map[string]*engine.ServiceConfig{},
	}

	resolved, err := ResolveStack(cat, ws)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resolved.StackName != "php-api-lambda" {
		t.Errorf("expected stack name 'php-api-lambda', got %q", resolved.StackName)
	}

	expected := []string{"web-php"}
	if len(resolved.Modules) != len(expected) {
		t.Fatalf("expected %d modules, got %d: %v", len(expected), len(resolved.Modules), resolved.Modules)
	}
}

func TestResolveModules_DockerDestination(t *testing.T) {
	cat := buildTestCatalog()
	modules := []string{"network", "web-php"}

	resolved, err := ResolveModules(cat, modules, "docker")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(resolved) != 2 {
		t.Fatalf("expected 2 resolved modules, got %d", len(resolved))
	}

	if resolved[0].Name != "network" {
		t.Errorf("expected first module 'network', got %q", resolved[0].Name)
	}
	if resolved[0].TerraformSource != "./terraform/docker" {
		t.Errorf("expected terraform source './terraform/docker', got %q", resolved[0].TerraformSource)
	}

	if resolved[1].Name != "web-php" {
		t.Errorf("expected second module 'web-php', got %q", resolved[1].Name)
	}
	if resolved[1].TerraformSource != "./terraform/docker" {
		t.Errorf("expected terraform source './terraform/docker', got %q", resolved[1].TerraformSource)
	}
}

func TestResolveModules_UnsupportedDestination(t *testing.T) {
	cat := buildTestCatalog()
	// network only supports docker
	modules := []string{"network", "web-php"}

	_, err := ResolveModules(cat, modules, "aws-lambda")
	if err == nil {
		t.Fatal("expected error for unsupported destination")
	}

	errMsg := err.Error()
	if !contains(errMsg, "network") {
		t.Errorf("error should mention the module 'network': %s", errMsg)
	}
	if !contains(errMsg, "aws-lambda") {
		t.Errorf("error should mention the destination 'aws-lambda': %s", errMsg)
	}
}

func TestResolveModules_MissingDependency(t *testing.T) {
	cat := buildTestCatalog()
	// web-php requires "network", but we only resolve web-php
	modules := []string{"web-php"}

	_, err := ResolveModules(cat, modules, "docker")
	if err == nil {
		t.Fatal("expected error for missing dependency")
	}

	errMsg := err.Error()
	if !contains(errMsg, "web-php") {
		t.Errorf("error should mention the module 'web-php': %s", errMsg)
	}
	if !contains(errMsg, "network") {
		t.Errorf("error should mention the missing dependency 'network': %s", errMsg)
	}
}

func TestResolveModules_UnknownModule(t *testing.T) {
	cat := buildTestCatalog()
	modules := []string{"nonexistent"}

	_, err := ResolveModules(cat, modules, "docker")
	if err == nil {
		t.Fatal("expected error for unknown module")
	}

	errMsg := err.Error()
	if !contains(errMsg, "nonexistent") {
		t.Errorf("error should mention the unknown module: %s", errMsg)
	}
}

func TestResolveModules_AwsLambdaWebPhpOnly(t *testing.T) {
	cat := buildTestCatalog()
	// web-php supports aws-lambda and requires "network",
	// but on aws-lambda the network module is not available.
	// However, web-php requires "network" capability — this should fail
	// unless we only pass modules that satisfy deps.
	modules := []string{"web-php"}

	_, err := ResolveModules(cat, modules, "aws-lambda")
	if err == nil {
		t.Fatal("expected error because web-php requires 'network' which is not provided")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
