package resolver

import (
	"fmt"
	"sort"
	"strings"

	engine "github.com/yoimachi/engine"
	"github.com/yoimachi/engine/catalog"
)

// ResolvedStack contains the stack name and the ordered list of module names
// to resolve for a given workspace.
type ResolvedStack struct {
	StackName string
	Modules   []string // ordered list of module names to resolve
}

// ResolvedModule contains a resolved module with its concrete Terraform source
// and dependency information.
type ResolvedModule struct {
	Name            string
	TerraformSource string
	Requires        []string
	Provides        []string
}

// stackMapping maps app.type values to stack manifest names in the catalog.
var stackMapping = map[string]string{
	"symfony": "symfony-web",
	"php-api": "php-api-lambda",
	"laravel": "laravel-web",
}

// ResolveStack takes a catalog and a normalized workspace, resolves the stack
// type to a list of base modules plus activated optional services.
// Returns an error listing available stacks if the type is unknown.
func ResolveStack(cat *catalog.Catalog, workspace *engine.NormalizedWorkspace) (*ResolvedStack, error) {
	// Map app.type to stack manifest name
	stackName, ok := stackMapping[workspace.App.Type]
	if !ok {
		available := availableStackTypes()
		return nil, fmt.Errorf(
			"unknown app type %q; available types: %s",
			workspace.App.Type, strings.Join(available, ", "),
		)
	}

	// Look up the stack in the catalog
	stack, err := cat.GetStack(stackName)
	if err != nil {
		available := availableStackTypes()
		return nil, fmt.Errorf(
			"stack %q (from app type %q) not found in catalog; available types: %s",
			stackName, workspace.App.Type, strings.Join(available, ", "),
		)
	}

	// Start with base modules
	modules := make([]string, len(stack.BaseModules))
	copy(modules, stack.BaseModules)

	// Add optional services that are enabled in the workspace
	// Sort service names for deterministic ordering
	serviceNames := make([]string, 0, len(stack.OptionalServices))
	for name := range stack.OptionalServices {
		serviceNames = append(serviceNames, name)
	}
	sort.Strings(serviceNames)

	for _, svcName := range serviceNames {
		svcDef := stack.OptionalServices[svcName]
		if wsSvc, exists := workspace.Services[svcName]; exists && wsSvc.Enabled {
			modules = append(modules, svcDef.Module)
		}
	}

	return &ResolvedStack{
		StackName: stackName,
		Modules:   modules,
	}, nil
}

// ResolveModules resolves each module name to a concrete Terraform source
// based on the destination. It checks requires/provides dependencies between modules.
// Returns an error if a module doesn't support the requested destination or
// if a dependency is not satisfied.
func ResolveModules(cat *catalog.Catalog, modules []string, destination string) ([]*ResolvedModule, error) {
	resolved := make([]*ResolvedModule, 0, len(modules))

	for _, modName := range modules {
		manifest, err := cat.GetModule(modName)
		if err != nil {
			return nil, fmt.Errorf("resolving module %q: %w", modName, err)
		}

		// Check if the module supports the requested destination
		destSource, ok := manifest.SupportedDestinations[destination]
		if !ok {
			supportedDests := make([]string, 0, len(manifest.SupportedDestinations))
			for d := range manifest.SupportedDestinations {
				supportedDests = append(supportedDests, d)
			}
			sort.Strings(supportedDests)
			return nil, fmt.Errorf(
				"module %q does not support destination %q; supported destinations: %s",
				modName, destination, strings.Join(supportedDests, ", "),
			)
		}

		resolved = append(resolved, &ResolvedModule{
			Name:            modName,
			TerraformSource: destSource.TerraformSource,
			Requires:        manifest.Requires,
			Provides:        manifest.Provides,
		})
	}

	// Check requires/provides dependencies
	if err := checkDependencies(resolved); err != nil {
		return nil, err
	}

	return resolved, nil
}

// checkDependencies verifies that for each module's requires, there is another
// module in the resolved set that provides it.
func checkDependencies(modules []*ResolvedModule) error {
	// Build a set of all provided capabilities
	provided := make(map[string]bool)
	for _, m := range modules {
		// Each module provides its own name as a capability
		provided[m.Name] = true
		for _, p := range m.Provides {
			provided[p] = true
		}
	}

	// Check each module's requires
	for _, m := range modules {
		for _, req := range m.Requires {
			if !provided[req] {
				return fmt.Errorf(
					"module %q requires %q, but no module in the resolved set provides it",
					m.Name, req,
				)
			}
		}
	}

	return nil
}

// availableStackTypes returns the sorted list of known app types.
func availableStackTypes() []string {
	types := make([]string, 0, len(stackMapping))
	for t := range stackMapping {
		types = append(types, t)
	}
	sort.Strings(types)
	return types
}
