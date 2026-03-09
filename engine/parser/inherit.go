package parser

import (
	"fmt"
	"strings"

	engine "github.com/yoimachi/engine"
)

// ResolveInheritance resolves workspace inheritance in the model.
// Modifies the model in place, filling in inherited values.
// After resolution, the Inherits field is cleared on each resolved workspace.
func ResolveInheritance(model *engine.NormalizedModel) error {
	resolved := make(map[string]bool)

	for name := range model.Workspaces {
		if err := resolveWorkspace(model, name, resolved, nil); err != nil {
			return err
		}
	}
	return nil
}

// resolveWorkspace recursively resolves a single workspace's inheritance chain.
// visited tracks the current chain for cycle detection.
// resolved tracks already-resolved workspaces to avoid re-processing.
func resolveWorkspace(model *engine.NormalizedModel, name string, resolved map[string]bool, visited []string) error {
	if resolved[name] {
		return nil
	}

	ws := model.Workspaces[name]
	if ws.Inherits == "" {
		resolved[name] = true
		return nil
	}

	// Cycle detection
	for _, v := range visited {
		if v == name {
			cycle := append(visited, name)
			return &engine.YoimachiError{
				Phase:     "parsing",
				Code:      "CYCLE_DETECTED",
				Workspace: name,
				Message:   fmt.Sprintf("circular inheritance detected: %s", strings.Join(cycle, " → ")),
			}
		}
	}

	// Check parent exists
	parent, ok := model.Workspaces[ws.Inherits]
	if !ok {
		return &engine.YoimachiError{
			Phase:     "parsing",
			Code:      "PARENT_NOT_FOUND",
			Workspace: name,
			Message:   fmt.Sprintf("workspace '%s' inherits from '%s' which does not exist", name, ws.Inherits),
		}
	}

	// Resolve parent first (if it also inherits)
	if err := resolveWorkspace(model, ws.Inherits, resolved, append(visited, name)); err != nil {
		return err
	}

	// Deep merge parent into child (child values take priority)
	mergeWorkspace(ws, parent)

	// Clear inherits after resolution
	ws.Inherits = ""
	resolved[name] = true
	return nil
}

// mergeWorkspace deep-merges parent values into child.
// Child values take priority over parent values.
func mergeWorkspace(child, parent *engine.NormalizedWorkspace) {
	// Scalar fields: use child if non-empty, else parent
	if child.Destination == "" {
		child.Destination = parent.Destination
	}
	if child.Domain == "" {
		child.Domain = parent.Domain
	}

	// App: merge field by field
	mergeAppConfig(&child.App, &parent.App)

	// Services: merge maps
	child.Services = mergeMaps(child.Services, parent.Services, mergeServiceConfig)

	// Workers: merge maps
	child.Workers = mergeMaps(child.Workers, parent.Workers, mergeWorkerConfig)

	// Env: merge maps (child keys override)
	child.Env = mergeStringMaps(child.Env, parent.Env)
}

// mergeAppConfig merges parent app config into child.
// Each non-empty child field overrides the parent field.
func mergeAppConfig(child, parent *engine.AppConfig) {
	if child.Type == "" {
		child.Type = parent.Type
	}
	if child.Runtime == "" {
		child.Runtime = parent.Runtime
	}
	if child.ApplicationPath == "" {
		child.ApplicationPath = parent.ApplicationPath
	}
	if child.DocumentRoot == "" {
		child.DocumentRoot = parent.DocumentRoot
	}
	if child.Entrypoint == "" {
		child.Entrypoint = parent.Entrypoint
	}
	if child.PHPVersion == "" {
		child.PHPVersion = parent.PHPVersion
	}
}

// mergeMaps merges two maps of pointer values. Child keys override parent keys.
// Parent keys not present in child are preserved.
func mergeMaps[V any](child, parent map[string]*V, mergeFunc func(*V, *V) *V) map[string]*V {
	if parent == nil && child == nil {
		return nil
	}
	result := make(map[string]*V)

	// Copy parent entries first
	for k, v := range parent {
		result[k] = v
	}

	// Child entries override parent
	for k, v := range child {
		if pv, ok := result[k]; ok && mergeFunc != nil {
			result[k] = mergeFunc(v, pv)
		} else {
			result[k] = v
		}
	}

	return result
}

// mergeServiceConfig merges a child service config with a parent service config.
func mergeServiceConfig(child, parent *engine.ServiceConfig) *engine.ServiceConfig {
	if child == nil {
		return parent
	}
	// Child takes full priority for service config — the Enabled flag and Options are the child's
	return child
}

// mergeWorkerConfig merges a child worker config with a parent worker config.
func mergeWorkerConfig(child, parent *engine.WorkerConfig) *engine.WorkerConfig {
	if child == nil {
		return parent
	}
	return child
}

// mergeStringMaps merges two string maps. Child keys override parent keys.
func mergeStringMaps(child, parent map[string]string) map[string]string {
	if parent == nil && child == nil {
		return nil
	}
	result := make(map[string]string)
	for k, v := range parent {
		result[k] = v
	}
	for k, v := range child {
		result[k] = v
	}
	return result
}
