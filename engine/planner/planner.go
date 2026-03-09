package planner

import (
	"fmt"
	"sort"
	"strings"

	engine "github.com/yoimachi/engine"
	"github.com/yoimachi/engine/resolver"
)

// BuildGraph constructs a DependencyGraph from resolved modules.
// It creates a GraphNode for each module and detects cycles using DFS.
// Returns an error describing the cycle if one is found.
func BuildGraph(modules []*resolver.ResolvedModule) (*engine.DependencyGraph, error) {
	graph := &engine.DependencyGraph{
		Nodes: make(map[string]*engine.GraphNode, len(modules)),
	}

	for _, m := range modules {
		graph.Nodes[m.Name] = &engine.GraphNode{
			Module:   m.Name,
			Requires: m.Requires,
			Provides: m.Provides,
		}
	}

	if err := detectCycles(graph); err != nil {
		return nil, err
	}

	return graph, nil
}

// detectCycles uses DFS with a visited/in-stack tracking to find cycles.
func detectCycles(graph *engine.DependencyGraph) error {
	const (
		unvisited = 0
		inStack   = 1
		visited   = 2
	)

	state := make(map[string]int, len(graph.Nodes))
	parent := make(map[string]string, len(graph.Nodes))

	// Sort node names for deterministic cycle detection order.
	nodeNames := make([]string, 0, len(graph.Nodes))
	for name := range graph.Nodes {
		nodeNames = append(nodeNames, name)
	}
	sort.Strings(nodeNames)

	var dfs func(name string) error
	dfs = func(name string) error {
		state[name] = inStack

		node, exists := graph.Nodes[name]
		if !exists {
			return nil
		}

		for _, req := range node.Requires {
			if _, nodeExists := graph.Nodes[req]; !nodeExists {
				// Dependency not in graph — skip (handled by resolver).
				continue
			}

			switch state[req] {
			case inStack:
				// Cycle detected — reconstruct the cycle path.
				cycle := []string{req, name}
				cur := name
				for cur != req {
					cur = parent[cur]
					cycle = append(cycle, cur)
				}
				// Reverse to get the cycle in order.
				for i, j := 0, len(cycle)-1; i < j; i, j = i+1, j-1 {
					cycle[i], cycle[j] = cycle[j], cycle[i]
				}
				return fmt.Errorf(
					"circular dependency detected: %s",
					strings.Join(cycle, " → "),
				)
			case unvisited:
				parent[req] = name
				if err := dfs(req); err != nil {
					return err
				}
			}
		}

		state[name] = visited
		return nil
	}

	for _, name := range nodeNames {
		if state[name] == unvisited {
			if err := dfs(name); err != nil {
				return err
			}
		}
	}

	return nil
}

// Plan produces a CompositionPlan from the dependency graph and workspace config.
// It performs a topological sort (Kahn's algorithm) to order modules, then
// creates PlannedModules with variables from the workspace, adds providers
// based on destination, and includes workspace env vars.
// Plan produces a CompositionPlan from the dependency graph and workspace config.
// It performs a topological sort (Kahn's algorithm) to order modules, then
// creates PlannedModules with variables from the workspace, adds providers
// based on destination, and includes workspace env vars.
// Propage les variables utilisateur et injecte les env vars de connexion des services.
func Plan(graph *engine.DependencyGraph, workspace *engine.NormalizedWorkspace) (*engine.CompositionPlan, error) {
	order, err := topologicalSort(graph)
	if err != nil {
		return nil, fmt.Errorf("topological sort failed: %w", err)
	}

	// Construire la liste des modules planifiés avec variables adaptées par module.
	modules := make([]engine.PlannedModule, 0, len(order))
	for _, name := range order {
		node := graph.Nodes[name]

		// Filtrer les requires pour ne garder que les modules présents dans le graphe.
		dependsOn := make([]string, 0)
		for _, req := range node.Requires {
			if _, exists := graph.Nodes[req]; exists {
				dependsOn = append(dependsOn, req)
			}
		}

		// Construire les variables spécifiques à ce module.
		variables := buildModuleVariables(name, workspace)

		// Injecter les env vars de connexion des services dans le module applicatif (web-php).
		if name == "web-php" {
			injectServiceEnvVars(variables, workspace)
		}

		modules = append(modules, engine.PlannedModule{
			Name:            name,
			TerraformSource: fmt.Sprintf("./modules/%s/terraform/%s", name, workspace.Destination),
			Variables:       variables,
			DependsOn:       dependsOn,
		})
	}

	providers := buildProviders(workspace.Destination)

	env := make(map[string]string)
	for k, v := range workspace.Env {
		env[k] = v
	}

	return &engine.CompositionPlan{
		Workspace:   workspace.Name,
		Destination: workspace.Destination,
		Domain:      workspace.Domain,
		Modules:     modules,
		Providers:   providers,
		Env:         env,
	}, nil
}

// topologicalSort performs Kahn's algorithm on the dependency graph.
// Returns the modules in topological order (dependencies first).
// topologicalSort performs Kahn's algorithm on the dependency graph.
// Returns the modules in topological order (dependencies first).
func topologicalSort(graph *engine.DependencyGraph) ([]string, error) {
	// Build adjacency list and compute in-degrees.
	// Use deduplicated requires to avoid counting duplicate edges.
	inDegree := make(map[string]int, len(graph.Nodes))
	// adjacency: maps a dependency to the list of modules that depend on it.
	adjacency := make(map[string][]string, len(graph.Nodes))

	for name := range graph.Nodes {
		inDegree[name] = 0
	}

	for _, node := range graph.Nodes {
		// Deduplicate requires to avoid double-counting edges.
		seen := make(map[string]bool)
		for _, req := range node.Requires {
			if _, exists := graph.Nodes[req]; !exists {
				continue // External dependency, skip.
			}
			if seen[req] {
				continue // Already counted this edge.
			}
			seen[req] = true
			inDegree[node.Module]++
			adjacency[req] = append(adjacency[req], node.Module)
		}
	}

	// Initialize queue with nodes that have no dependencies.
	queue := make([]string, 0)
	for name, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, name)
		}
	}
	sort.Strings(queue) // Deterministic ordering.

	var order []string
	for len(queue) > 0 {
		// Pop from front.
		current := queue[0]
		queue = queue[1:]
		order = append(order, current)

		// For each node that depends on current, decrement in-degree.
		dependents := adjacency[current]
		sort.Strings(dependents)
		for _, dep := range dependents {
			inDegree[dep]--
			if inDegree[dep] == 0 {
				queue = append(queue, dep)
			}
		}
		sort.Strings(queue) // Keep queue sorted for determinism.
	}

	if len(order) != len(graph.Nodes) {
		return nil, fmt.Errorf("cycle detected in dependency graph: could not complete topological sort")
	}

	return order, nil
}

// buildVariables maps workspace app config fields to module input variables.
// buildModuleVariables construit les variables spécifiques à un module donné
// à partir de la configuration du workspace. Chaque module reçoit uniquement
// les variables qui lui sont pertinentes.
func buildModuleVariables(moduleName string, workspace *engine.NormalizedWorkspace) map[string]string {
	vars := make(map[string]string)

	switch moduleName {
	case "web-php":
		// Le module applicatif reçoit toutes les variables utilisateur.
		if workspace.App.PHPVersion != "" {
			vars["php_version"] = workspace.App.PHPVersion
		}
		if workspace.App.DocumentRoot != "" {
			vars["document_root"] = workspace.App.DocumentRoot
		}
		if workspace.App.Entrypoint != "" {
			vars["entrypoint"] = workspace.App.Entrypoint
		}
		if workspace.Domain != "" {
			vars["domain"] = workspace.Domain
		}
		if workspace.App.ApplicationPath != "" {
			vars["application_path"] = workspace.App.ApplicationPath
		}
		if workspace.App.Runtime != "" {
			vars["runtime"] = workspace.App.Runtime
		}

	case "network":
		// Le module réseau reçoit le nom du workspace comme identifiant.
		if workspace.Name != "" {
			vars["name"] = workspace.Name
		}

	case "traefik":
		// Le module reverse proxy reçoit le nom et le domaine.
		if workspace.Name != "" {
			vars["name"] = workspace.Name
		}
		if workspace.Domain != "" {
			vars["domain"] = workspace.Domain
		}

	case "postgres", "redis":
		// Les modules de service reçoivent le nom du workspace.
		if workspace.Name != "" {
			vars["name"] = workspace.Name
		}

	default:
		// Pour les modules inconnus, propager toutes les variables utilisateur
		// comme comportement par défaut.
		if workspace.App.PHPVersion != "" {
			vars["php_version"] = workspace.App.PHPVersion
		}
		if workspace.App.DocumentRoot != "" {
			vars["document_root"] = workspace.App.DocumentRoot
		}
		if workspace.App.Entrypoint != "" {
			vars["entrypoint"] = workspace.App.Entrypoint
		}
		if workspace.Domain != "" {
			vars["domain"] = workspace.Domain
		}
		if workspace.App.ApplicationPath != "" {
			vars["application_path"] = workspace.App.ApplicationPath
		}
		if workspace.App.Runtime != "" {
			vars["runtime"] = workspace.App.Runtime
		}
	}

	return vars
}

// serviceEnvVars définit les variables d'environnement de connexion
// injectées dans le module applicatif pour chaque service activé.
var serviceEnvVars = map[string]map[string]string{
	"postgres": {
		"DATABASE_URL": "postgresql://postgres:postgres@postgres:5432/app",
	},
	"redis": {
		"REDIS_URL": "redis://redis:6379",
	},
}

// injectServiceEnvVars injecte les variables d'environnement de connexion
// des services activés dans les variables du module applicatif (web-php).
// Exigence 11.4 : les env vars de connexion des services sont propagées au module applicatif.
func injectServiceEnvVars(variables map[string]string, workspace *engine.NormalizedWorkspace) {
	// Trier les noms de services pour un résultat déterministe.
	serviceNames := make([]string, 0, len(workspace.Services))
	for name := range workspace.Services {
		serviceNames = append(serviceNames, name)
	}
	sort.Strings(serviceNames)

	for _, svcName := range serviceNames {
		svc := workspace.Services[svcName]
		if !svc.Enabled {
			continue
		}

		// Injecter les env vars de connexion définies pour ce service.
		envVars, ok := serviceEnvVars[svcName]
		if !ok {
			continue
		}

		// Trier les clés pour le déterminisme.
		keys := make([]string, 0, len(envVars))
		for k := range envVars {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, k := range keys {
			variables[k] = envVars[k]
		}
	}
}

// buildProviders returns the provider configurations based on destination.
func buildProviders(destination string) []engine.ProviderConfig {
	switch destination {
	case "docker":
		return []engine.ProviderConfig{{
			Name:    "docker",
			Source:  "kreuzwerker/docker",
			Version: "~> 3.0",
		}}
	case "aws-lambda":
		return []engine.ProviderConfig{{
			Name:    "aws",
			Source:  "hashicorp/aws",
			Version: "~> 5.0",
		}}
	default:
		return nil
	}
}
