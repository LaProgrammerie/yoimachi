package catalog

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	engine "github.com/yoimachi/engine"
	"github.com/yoimachi/engine/testutil"
	"gopkg.in/yaml.v3"
	"pgregory.net/rapid"
)

// Feature: yoimachi-platform, Property 6: Chargement du catalogue
// For any set of valid YAML manifest files, the loaded Catalog must contain
// exactly one manifest per file with all metadata preserved.
//
// **Validates: Requirements 3.1, 4.1**

func TestProperty_P6_CatalogLoading(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		// Generate random stacks and modules
		numStacks := rapid.IntRange(1, 4).Draw(rt, "num_stacks")
		numModules := rapid.IntRange(1, 5).Draw(rt, "num_modules")

		stacks := make(map[string]*engine.StackManifest)
		modules := make(map[string]*engine.ModuleManifest)

		// Generate unique stacks
		for i := 0; i < numStacks; i++ {
			sm := testutil.GenStackManifest(rt)
			sm.Name = fmt.Sprintf("%s-%d", sm.Name, i)
			stacks[sm.Name] = sm
		}

		// Generate unique modules
		for i := 0; i < numModules; i++ {
			mm := testutil.GenModuleManifest(rt)
			mm.Name = fmt.Sprintf("%s-%d", mm.Name, i)
			modules[mm.Name] = mm
		}

		// Ensure stacks only reference modules that exist in our set.
		moduleNames := make([]string, 0, len(modules))
		for name := range modules {
			moduleNames = append(moduleNames, name)
		}
		for _, sm := range stacks {
			if len(moduleNames) > 0 {
				numBase := rapid.IntRange(0, len(moduleNames)).Draw(rt, "num_base_for_"+sm.Name)
				sm.BaseModules = moduleNames[:numBase]
			} else {
				sm.BaseModules = nil
			}
		}

		// Write manifests to temp directory
		dir := t.TempDir()
		stacksDir := filepath.Join(dir, "stacks")
		modulesDir := filepath.Join(dir, "modules")

		for name, sm := range stacks {
			d := filepath.Join(stacksDir, name)
			if err := os.MkdirAll(d, 0o755); err != nil {
				t.Fatalf("mkdir %s: %v", d, err)
			}
			data, err := yaml.Marshal(sm)
			if err != nil {
				t.Fatalf("marshal stack %q: %v", name, err)
			}
			if err := os.WriteFile(filepath.Join(d, "stack.yaml"), data, 0o644); err != nil {
				t.Fatalf("write stack %q: %v", name, err)
			}
		}

		for name, mm := range modules {
			d := filepath.Join(modulesDir, name)
			if err := os.MkdirAll(d, 0o755); err != nil {
				t.Fatalf("mkdir %s: %v", d, err)
			}
			data, err := yaml.Marshal(mm)
			if err != nil {
				t.Fatalf("marshal module %q: %v", name, err)
			}
			if err := os.WriteFile(filepath.Join(d, "module.yaml"), data, 0o644); err != nil {
				t.Fatalf("write module %q: %v", name, err)
			}
		}

		// Load the catalog
		cat, err := Load(dir)
		if err != nil {
			t.Fatalf("Load failed: %v", err)
		}

		// Property: exactly one manifest per file
		if len(cat.Stacks) != len(stacks) {
			t.Fatalf("expected %d stacks, got %d", len(stacks), len(cat.Stacks))
		}
		if len(cat.Modules) != len(modules) {
			t.Fatalf("expected %d modules, got %d", len(modules), len(cat.Modules))
		}

		// Property: all metadata preserved for stacks
		for name, expected := range stacks {
			loaded, err := cat.GetStack(name)
			if err != nil {
				t.Fatalf("GetStack(%q) failed: %v", name, err)
			}
			if loaded.Name != expected.Name {
				t.Fatalf("stack %q: name mismatch: %q vs %q", name, loaded.Name, expected.Name)
			}
			if loaded.Kind != expected.Kind {
				t.Fatalf("stack %q: kind mismatch: %q vs %q", name, loaded.Kind, expected.Kind)
			}
			if loaded.Description != expected.Description {
				t.Fatalf("stack %q: description mismatch", name)
			}
			if len(loaded.SupportedDestinations) != len(expected.SupportedDestinations) {
				t.Fatalf("stack %q: destinations count mismatch: %d vs %d",
					name, len(loaded.SupportedDestinations), len(expected.SupportedDestinations))
			}
			if len(loaded.BaseModules) != len(expected.BaseModules) {
				t.Fatalf("stack %q: base_modules count mismatch: %d vs %d",
					name, len(loaded.BaseModules), len(expected.BaseModules))
			}
			if loaded.Defaults.App.Runtime != expected.Defaults.App.Runtime {
				t.Fatalf("stack %q: defaults.app.runtime mismatch: %q vs %q",
					name, loaded.Defaults.App.Runtime, expected.Defaults.App.Runtime)
			}
			if len(loaded.OptionalServices) != len(expected.OptionalServices) {
				t.Fatalf("stack %q: optional_services count mismatch", name)
			}
			if len(loaded.OptionalWorkers) != len(expected.OptionalWorkers) {
				t.Fatalf("stack %q: optional_workers count mismatch", name)
			}
		}

		// Property: all metadata preserved for modules
		for name, expected := range modules {
			loaded, err := cat.GetModule(name)
			if err != nil {
				t.Fatalf("GetModule(%q) failed: %v", name, err)
			}
			if loaded.Name != expected.Name {
				t.Fatalf("module %q: name mismatch: %q vs %q", name, loaded.Name, expected.Name)
			}
			if loaded.Kind != expected.Kind {
				t.Fatalf("module %q: kind mismatch: %q vs %q", name, loaded.Kind, expected.Kind)
			}
			if loaded.Description != expected.Description {
				t.Fatalf("module %q: description mismatch", name)
			}
			if len(loaded.Inputs) != len(expected.Inputs) {
				t.Fatalf("module %q: inputs count mismatch: %d vs %d",
					name, len(loaded.Inputs), len(expected.Inputs))
			}
			if len(loaded.SupportedDestinations) != len(expected.SupportedDestinations) {
				t.Fatalf("module %q: destinations count mismatch: %d vs %d",
					name, len(loaded.SupportedDestinations), len(expected.SupportedDestinations))
			}
			for dest, expectedSrc := range expected.SupportedDestinations {
				loadedSrc, ok := loaded.SupportedDestinations[dest]
				if !ok {
					t.Fatalf("module %q: missing destination %q", name, dest)
				}
				if loadedSrc.TerraformSource != expectedSrc.TerraformSource {
					t.Fatalf("module %q dest %q: terraform_source mismatch: %q vs %q",
						name, dest, loadedSrc.TerraformSource, expectedSrc.TerraformSource)
				}
			}
		}
	})
}
