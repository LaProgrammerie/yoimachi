package catalog

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	engine "github.com/yoimachi/engine"
	"gopkg.in/yaml.v3"
)

// Catalog contient les stacks et modules chargés.
type Catalog struct {
	Stacks  map[string]*engine.StackManifest
	Modules map[string]*engine.ModuleManifest
}

// Load charge tous les manifestes depuis les répertoires stacks/ et modules/.
// Valide la cohérence (destinations supportées, dépendances déclarées).
func Load(catalogDir string) (*Catalog, error) {
	c := &Catalog{
		Stacks:  make(map[string]*engine.StackManifest),
		Modules: make(map[string]*engine.ModuleManifest),
	}

	// Load stacks from catalogDir/stacks/*/stack.yaml
	stacksDir := filepath.Join(catalogDir, "stacks")
	if err := c.loadStacks(stacksDir); err != nil {
		return nil, fmt.Errorf("loading stacks: %w", err)
	}

	// Load modules from catalogDir/modules/*/module.yaml
	modulesDir := filepath.Join(catalogDir, "modules")
	if err := c.loadModules(modulesDir); err != nil {
		return nil, fmt.Errorf("loading modules: %w", err)
	}

	// Validate consistency
	if err := c.validateConsistency(); err != nil {
		return nil, err
	}

	return c, nil
}

// GetStack retourne un manifeste de stack par nom, ou une erreur
// listant les stacks disponibles.
func (c *Catalog) GetStack(name string) (*engine.StackManifest, error) {
	s, ok := c.Stacks[name]
	if !ok {
		available := c.availableStacks()
		return nil, fmt.Errorf("stack %q not found; available stacks: %s", name, strings.Join(available, ", "))
	}
	return s, nil
}

// GetModule retourne un manifeste de module par nom, ou une erreur
// listant les modules disponibles.
func (c *Catalog) GetModule(name string) (*engine.ModuleManifest, error) {
	m, ok := c.Modules[name]
	if !ok {
		available := c.availableModules()
		return nil, fmt.Errorf("module %q not found; available modules: %s", name, strings.Join(available, ", "))
	}
	return m, nil
}

func (c *Catalog) loadStacks(stacksDir string) error {
	entries, err := os.ReadDir(stacksDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // No stacks directory is valid (empty catalog)
		}
		return fmt.Errorf("reading stacks directory: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		manifestPath := filepath.Join(stacksDir, entry.Name(), "stack.yaml")
		data, err := os.ReadFile(manifestPath)
		if err != nil {
			if os.IsNotExist(err) {
				continue // Skip directories without stack.yaml
			}
			return fmt.Errorf("reading %s: %w", manifestPath, err)
		}

		var sm engine.StackManifest
		if err := yaml.Unmarshal(data, &sm); err != nil {
			return fmt.Errorf("parsing %s: %w", manifestPath, err)
		}

		if sm.Name == "" {
			return fmt.Errorf("stack manifest %s: missing required field 'name'", manifestPath)
		}
		if sm.Kind != "stack" {
			return fmt.Errorf("stack manifest %s: expected kind 'stack', got %q", manifestPath, sm.Kind)
		}

		c.Stacks[sm.Name] = &sm
	}

	return nil
}

func (c *Catalog) loadModules(modulesDir string) error {
	entries, err := os.ReadDir(modulesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // No modules directory is valid (empty catalog)
		}
		return fmt.Errorf("reading modules directory: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		manifestPath := filepath.Join(modulesDir, entry.Name(), "module.yaml")
		data, err := os.ReadFile(manifestPath)
		if err != nil {
			if os.IsNotExist(err) {
				continue // Skip directories without module.yaml
			}
			return fmt.Errorf("reading %s: %w", manifestPath, err)
		}

		var mm engine.ModuleManifest
		if err := yaml.Unmarshal(data, &mm); err != nil {
			return fmt.Errorf("parsing %s: %w", manifestPath, err)
		}

		if mm.Name == "" {
			return fmt.Errorf("module manifest %s: missing required field 'name'", manifestPath)
		}
		if mm.Kind != "module" {
			return fmt.Errorf("module manifest %s: expected kind 'module', got %q", manifestPath, mm.Kind)
		}

		c.Modules[mm.Name] = &mm
	}

	return nil
}

// validateConsistency checks that all base_modules referenced by stacks
// exist in the modules catalog.
func (c *Catalog) validateConsistency() error {
	var errs []string

	for stackName, stack := range c.Stacks {
		for _, baseModule := range stack.BaseModules {
			if _, ok := c.Modules[baseModule]; !ok {
				errs = append(errs, fmt.Sprintf(
					"stack %q references base module %q which is not in the catalog; available modules: %s",
					stackName, baseModule, strings.Join(c.availableModules(), ", "),
				))
			}
		}
	}

	// Sort errors for deterministic output
	sort.Strings(errs)

	if len(errs) > 0 {
		return fmt.Errorf("catalog consistency errors:\n  %s", strings.Join(errs, "\n  "))
	}

	return nil
}

func (c *Catalog) availableStacks() []string {
	names := make([]string, 0, len(c.Stacks))
	for name := range c.Stacks {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (c *Catalog) availableModules() []string {
	names := make([]string, 0, len(c.Modules))
	for name := range c.Modules {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
