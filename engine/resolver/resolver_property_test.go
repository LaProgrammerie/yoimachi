package resolver

import (
	"testing"

	engine "github.com/yoimachi/engine"
	"github.com/yoimachi/engine/catalog"
	"github.com/yoimachi/engine/testutil"
	"pgregory.net/rapid"
)

// Feature: yoimachi-platform, Property 7: Résolution de stack — présence des services selon leur état
// **Validates: Requirements 3.2, 3.3, 3.4**
//
// For any workspace with a valid stack type and optional services,
// the resolved modules must include base modules + enabled services,
// excluding disabled/absent services.
func TestProperty_P7_ResolveStackServices(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a stack manifest with known base modules and optional services
		stackManifest := testutil.GenStackManifest(t)

		// Generate a workspace that references a valid app type
		workspace := testutil.GenNormalizedWorkspace(t)

		// Build a catalog with this stack and all referenced modules
		cat := &catalog.Catalog{
			Stacks:  make(map[string]*engine.StackManifest),
			Modules: make(map[string]*engine.ModuleManifest),
		}

		// Register the stack under a known app type mapping
		appType := rapid.SampledFrom([]string{"symfony", "php-api", "laravel"}).Draw(t, "app_type")
		stackName := stackMapping[appType]
		stackManifest.Name = stackName
		cat.Stacks[stackName] = stackManifest

		// Set the workspace app type
		workspace.App.Type = appType

		// Register all base modules in the catalog
		for _, modName := range stackManifest.BaseModules {
			cat.Modules[modName] = &engine.ModuleManifest{
				Name: modName,
				Kind: "module",
				SupportedDestinations: map[string]engine.DestinationSource{
					"docker":     {TerraformSource: "./terraform/docker"},
					"aws-lambda": {TerraformSource: "./terraform/aws-lambda"},
				},
			}
		}

		// Register all optional service modules in the catalog
		for _, svcDef := range stackManifest.OptionalServices {
			cat.Modules[svcDef.Module] = &engine.ModuleManifest{
				Name: svcDef.Module,
				Kind: "module",
				SupportedDestinations: map[string]engine.DestinationSource{
					"docker":     {TerraformSource: "./terraform/docker"},
					"aws-lambda": {TerraformSource: "./terraform/aws-lambda"},
				},
			}
		}

		// Resolve the stack
		resolved, err := ResolveStack(cat, workspace)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Build a set of resolved module names
		resolvedSet := make(map[string]bool)
		for _, mod := range resolved.Modules {
			resolvedSet[mod] = true
		}

		// Property: all base modules must be present
		for _, baseMod := range stackManifest.BaseModules {
			if !resolvedSet[baseMod] {
				t.Errorf("base module %q should be in resolved modules, but was not found", baseMod)
			}
		}

		// Property: enabled services must be present
		for svcName, svcDef := range stackManifest.OptionalServices {
			wsSvc, exists := workspace.Services[svcName]
			if exists && wsSvc.Enabled {
				if !resolvedSet[svcDef.Module] {
					t.Errorf("enabled service %q (module %q) should be in resolved modules", svcName, svcDef.Module)
				}
			}
		}

		// Property: disabled or absent services must NOT be present
		for svcName, svcDef := range stackManifest.OptionalServices {
			wsSvc, exists := workspace.Services[svcName]
			if !exists || !wsSvc.Enabled {
				if resolvedSet[svcDef.Module] {
					// Only flag if the module is not also a base module
					isBase := false
					for _, bm := range stackManifest.BaseModules {
						if bm == svcDef.Module {
							isBase = true
							break
						}
					}
					if !isBase {
						t.Errorf("disabled/absent service %q (module %q) should NOT be in resolved modules", svcName, svcDef.Module)
					}
				}
			}
		}
	})
}


// Feature: yoimachi-platform, Property 8: Résolution de module — source Terraform par destination
// **Validates: Requirement 4.3**
//
// For any module and supported destination, the resolver must return
// the terraform_source from the manifest.
func TestProperty_P8_TerraformSourceByDestination(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a module manifest with at least one destination
		manifest := testutil.GenModuleManifest(t)

		// Pick a supported destination from the manifest
		dests := make([]string, 0, len(manifest.SupportedDestinations))
		for d := range manifest.SupportedDestinations {
			dests = append(dests, d)
		}
		if len(dests) == 0 {
			t.Skip("no supported destinations")
		}
		dest := rapid.SampledFrom(dests).Draw(t, "destination")

		// Build a catalog with this module
		// The module has no requires, so no dependency issues
		manifestNoReqs := *manifest
		manifestNoReqs.Requires = nil

		cat := &catalog.Catalog{
			Stacks: make(map[string]*engine.StackManifest),
			Modules: map[string]*engine.ModuleManifest{
				manifestNoReqs.Name: &manifestNoReqs,
			},
		}

		// Resolve the single module
		resolved, err := ResolveModules(cat, []string{manifestNoReqs.Name}, dest)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(resolved) != 1 {
			t.Fatalf("expected 1 resolved module, got %d", len(resolved))
		}

		// Property: the terraform_source must match the manifest
		expectedSource := manifest.SupportedDestinations[dest].TerraformSource
		if resolved[0].TerraformSource != expectedSource {
			t.Errorf("expected terraform_source %q, got %q", expectedSource, resolved[0].TerraformSource)
		}
	})
}


// Feature: yoimachi-platform, Property 9: Satisfaction des dépendances entre modules
// **Validates: Requirement 4.5**
//
// For any set of resolved modules, each `requires` dependency must be
// present in the resolved set (either directly or via provides of another module).
func TestProperty_P9_DependencySatisfaction(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a set of modules with consistent requires/provides
		numModules := rapid.IntRange(2, 5).Draw(t, "num_modules")

		// Generate module names
		allNames := []string{"network", "web-php", "postgres", "redis", "traefik"}
		modPerm := rapid.Permutation(allNames)
		names := modPerm.Draw(t, "mod_names")[:numModules]

		// Pick a common destination
		dest := rapid.SampledFrom(testutil.MVPDestinations).Draw(t, "destination")

		// Build modules where each module only requires capabilities
		// provided by earlier modules (ensures satisfiability)
		modules := make(map[string]*engine.ModuleManifest)
		providedSoFar := make(map[string]bool)

		for i, name := range names {
			provides := []string{name} // each module provides its own name
			extraProv := rapid.SampledFrom([]string{"http_endpoint", "database", "cache", "network"}).Draw(t, "prov_"+name)
			provides = append(provides, extraProv)

			var requires []string
			if i > 0 {
				// Optionally require something already provided
				if rapid.Bool().Draw(t, "has_req_"+name) {
					provList := make([]string, 0, len(providedSoFar))
					for p := range providedSoFar {
						provList = append(provList, p)
					}
					if len(provList) > 0 {
						req := rapid.SampledFrom(provList).Draw(t, "req_"+name)
						requires = append(requires, req)
					}
				}
			}

			for _, p := range provides {
				providedSoFar[p] = true
			}

			modules[name] = &engine.ModuleManifest{
				Name:     name,
				Kind:     "module",
				Requires: requires,
				Provides: provides,
				SupportedDestinations: map[string]engine.DestinationSource{
					dest: {TerraformSource: "./terraform/" + dest},
				},
			}
		}

		cat := &catalog.Catalog{
			Stacks:  make(map[string]*engine.StackManifest),
			Modules: modules,
		}

		resolved, err := ResolveModules(cat, names, dest)
		if err != nil {
			t.Fatalf("unexpected error resolving modules with satisfied deps: %v", err)
		}

		// Property: for each resolved module, every requires must be
		// present in the provides of some other resolved module
		allProvided := make(map[string]bool)
		for _, rm := range resolved {
			allProvided[rm.Name] = true
			for _, p := range rm.Provides {
				allProvided[p] = true
			}
		}

		for _, rm := range resolved {
			for _, req := range rm.Requires {
				if !allProvided[req] {
					t.Errorf("module %q requires %q, but it is not provided by any resolved module", rm.Name, req)
				}
			}
		}
	})
}


// Feature: yoimachi-platform, Property 15: Filtrage des modules par destination
// **Validates: Requirement 10.5**
//
// For any config with destination aws-lambda, traefik and network modules
// must not appear in the resolved set (they are docker-only).
func TestProperty_P15_DestinationFiltering(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Build a realistic catalog matching the real manifests:
		// network and traefik only support docker
		cat := &catalog.Catalog{
			Stacks: make(map[string]*engine.StackManifest),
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

		// Generate a random subset of docker-only modules to try resolving on aws-lambda
		dockerOnlyModules := []string{"network", "traefik"}
		modToTest := rapid.SampledFrom(dockerOnlyModules).Draw(t, "docker_only_module")

		// Attempting to resolve a docker-only module for aws-lambda must fail
		_, err := ResolveModules(cat, []string{modToTest}, "aws-lambda")
		if err == nil {
			t.Errorf("expected error when resolving docker-only module %q for aws-lambda, but got none", modToTest)
		}

		// Also verify that web-php alone on aws-lambda fails due to missing network dependency
		_, err = ResolveModules(cat, []string{"web-php"}, "aws-lambda")
		if err == nil {
			t.Error("expected error when resolving web-php on aws-lambda without network provider")
		}
	})
}
