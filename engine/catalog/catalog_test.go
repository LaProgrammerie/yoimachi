package catalog

import (
	"os"
	"path/filepath"
	"testing"

	engine "github.com/yoimachi/engine"
	"gopkg.in/yaml.v3"
)

func TestLoadRealCatalog(t *testing.T) {
	// Load the real catalog from the project root.
	catalogDir := filepath.Join("..", "..", "catalog")
	cat, err := Load(catalogDir)
	if err != nil {
		t.Fatalf("Load(%q) failed: %v", catalogDir, err)
	}

	// Verify stacks
	expectedStacks := []string{"symfony-web", "php-api-lambda"}
	for _, name := range expectedStacks {
		s, err := cat.GetStack(name)
		if err != nil {
			t.Errorf("GetStack(%q) failed: %v", name, err)
			continue
		}
		if s.Kind != "stack" {
			t.Errorf("stack %q: expected kind 'stack', got %q", name, s.Kind)
		}
	}

	// Verify modules
	expectedModules := []string{"web-php", "postgres", "redis", "network", "traefik"}
	for _, name := range expectedModules {
		m, err := cat.GetModule(name)
		if err != nil {
			t.Errorf("GetModule(%q) failed: %v", name, err)
			continue
		}
		if m.Kind != "module" {
			t.Errorf("module %q: expected kind 'module', got %q", name, m.Kind)
		}
	}
}

func TestGetStackNotFound(t *testing.T) {
	cat := &Catalog{
		Stacks:  map[string]*engine.StackManifest{"symfony-web": {Name: "symfony-web"}},
		Modules: make(map[string]*engine.ModuleManifest),
	}

	_, err := cat.GetStack("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent stack")
	}
	// Error should list available stacks
	if got := err.Error(); !contains(got, "symfony-web") {
		t.Errorf("error should list available stacks, got: %s", got)
	}
}

func TestGetModuleNotFound(t *testing.T) {
	cat := &Catalog{
		Stacks:  make(map[string]*engine.StackManifest),
		Modules: map[string]*engine.ModuleManifest{"web-php": {Name: "web-php"}},
	}

	_, err := cat.GetModule("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent module")
	}
	// Error should list available modules
	if got := err.Error(); !contains(got, "web-php") {
		t.Errorf("error should list available modules, got: %s", got)
	}
}

func TestLoadEmptyCatalog(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "stacks"), 0o755)
	os.MkdirAll(filepath.Join(dir, "modules"), 0o755)

	cat, err := Load(dir)
	if err != nil {
		t.Fatalf("Load empty catalog failed: %v", err)
	}
	if len(cat.Stacks) != 0 {
		t.Errorf("expected 0 stacks, got %d", len(cat.Stacks))
	}
	if len(cat.Modules) != 0 {
		t.Errorf("expected 0 modules, got %d", len(cat.Modules))
	}
}

func TestLoadConsistencyError(t *testing.T) {
	dir := t.TempDir()
	stacksDir := filepath.Join(dir, "stacks", "bad-stack")
	os.MkdirAll(stacksDir, 0o755)
	os.MkdirAll(filepath.Join(dir, "modules"), 0o755)

	// Stack referencing a module that doesn't exist
	stack := engine.StackManifest{
		Name:        "bad-stack",
		Kind:        "stack",
		BaseModules: []string{"nonexistent-module"},
	}
	data, _ := yaml.Marshal(&stack)
	os.WriteFile(filepath.Join(stacksDir, "stack.yaml"), data, 0o644)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("expected consistency error")
	}
	if got := err.Error(); !contains(got, "nonexistent-module") {
		t.Errorf("error should mention missing module, got: %s", got)
	}
}

func TestLoadStackMetadataPreserved(t *testing.T) {
	catalogDir := filepath.Join("..", "..", "catalog")
	cat, err := Load(catalogDir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	// Verify symfony-web stack metadata
	sw, _ := cat.GetStack("symfony-web")
	if sw.Description != "Symfony web application with optional cache, database and workers." {
		t.Errorf("unexpected description: %s", sw.Description)
	}
	if len(sw.SupportedDestinations) != 2 {
		t.Errorf("expected 2 destinations, got %d", len(sw.SupportedDestinations))
	}
	if len(sw.BaseModules) != 2 {
		t.Errorf("expected 2 base modules, got %d", len(sw.BaseModules))
	}
	if sw.Defaults.App.Runtime != "frankenphp" {
		t.Errorf("expected default runtime 'frankenphp', got %q", sw.Defaults.App.Runtime)
	}

	// Verify web-php module metadata
	wp, _ := cat.GetModule("web-php")
	if len(wp.Inputs) != 4 {
		t.Errorf("expected 4 inputs for web-php, got %d", len(wp.Inputs))
	}
	if len(wp.SupportedDestinations) != 2 {
		t.Errorf("expected 2 destinations for web-php, got %d", len(wp.SupportedDestinations))
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstr(s, substr))
}

func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
