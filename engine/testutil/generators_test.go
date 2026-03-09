package testutil

import (
	"testing"

	"pgregory.net/rapid"
)

func TestGenAppConfig(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		cfg := GenAppConfig(t)
		if cfg.Type == "" {
			t.Fatal("AppConfig.Type must not be empty")
		}
		if cfg.Runtime == "" {
			t.Fatal("AppConfig.Runtime must not be empty")
		}
		if cfg.PHPVersion == "" {
			t.Fatal("AppConfig.PHPVersion must not be empty")
		}
	})
}

func TestGenNormalizedWorkspace(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		ws := GenNormalizedWorkspace(t)
		if ws.Name == "" {
			t.Fatal("Workspace.Name must not be empty")
		}
		if ws.Destination == "" {
			t.Fatal("Workspace.Destination must not be empty")
		}
		if ws.Domain == "" {
			t.Fatal("Workspace.Domain must not be empty")
		}
		// Destination must be in MVP set.
		found := false
		for _, d := range MVPDestinations {
			if ws.Destination == d {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("Workspace.Destination %q not in MVP set", ws.Destination)
		}
	})
}

func TestGenNormalizedModel(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		model := GenNormalizedModel(t)
		if len(model.Workspaces) == 0 {
			t.Fatal("Model must have at least one workspace")
		}
		if len(model.Workspaces) > 4 {
			t.Fatal("Model must have at most 4 workspaces")
		}
		for name, ws := range model.Workspaces {
			if ws.Name != name {
				t.Fatalf("Workspace name mismatch: key=%q, ws.Name=%q", name, ws.Name)
			}
		}
	})
}

func TestGenStackManifest(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		sm := GenStackManifest(t)
		if sm.Kind != "stack" {
			t.Fatalf("StackManifest.Kind must be 'stack', got %q", sm.Kind)
		}
		if len(sm.SupportedDestinations) == 0 {
			t.Fatal("StackManifest must have at least one supported destination")
		}
		if len(sm.BaseModules) == 0 {
			t.Fatal("StackManifest must have at least one base module")
		}
	})
}

func TestGenModuleManifest(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		mm := GenModuleManifest(t)
		if mm.Kind != "module" {
			t.Fatalf("ModuleManifest.Kind must be 'module', got %q", mm.Kind)
		}
		if len(mm.SupportedDestinations) == 0 {
			t.Fatal("ModuleManifest must have at least one supported destination")
		}
		for dest := range mm.SupportedDestinations {
			found := false
			for _, d := range MVPDestinations {
				if dest == d {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("ModuleManifest destination %q not in MVP set", dest)
			}
		}
	})
}

func TestGenCompositionPlan(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		plan := GenCompositionPlan(t)
		if plan.Destination == "" {
			t.Fatal("CompositionPlan.Destination must not be empty")
		}
		if len(plan.Modules) == 0 {
			t.Fatal("CompositionPlan must have at least one module")
		}
		if len(plan.Providers) == 0 {
			t.Fatal("CompositionPlan must have at least one provider")
		}
	})
}

func TestGenModuleDAG(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		nodes := GenModuleDAG(t)
		if len(nodes) < 2 {
			t.Fatal("DAG must have at least 2 nodes")
		}

		// Verify acyclicity: each node's requires must only reference
		// modules that appear earlier in the list.
		seen := make(map[string]bool)
		for _, node := range nodes {
			for _, req := range node.Requires {
				if !seen[req] {
					t.Fatalf("Module %q requires %q which hasn't appeared yet — cycle detected", node.Module, req)
				}
			}
			seen[node.Module] = true
		}
	})
}

func TestGenV1Config(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		data := GenV1Config(t)
		if len(data) == 0 {
			t.Fatal("V1 config must not be empty")
		}
	})
}

func TestGenV2Config(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		data := GenV2Config(t)
		if len(data) == 0 {
			t.Fatal("V2 config must not be empty")
		}
	})
}

func TestGenInvalidConfig(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		numErrors := rapid.IntRange(1, 4).Draw(t, "num_errors")
		data, errors := GenInvalidConfig(t, numErrors)
		if len(data) == 0 {
			t.Fatal("Invalid config must not be empty")
		}
		if len(errors) != numErrors {
			t.Fatalf("Expected %d errors, got %d", numErrors, len(errors))
		}
	})
}
