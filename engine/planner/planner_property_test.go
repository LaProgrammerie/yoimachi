package planner

import (
	"testing"

	engine "github.com/yoimachi/engine"
	"github.com/yoimachi/engine/resolver"
	"github.com/yoimachi/engine/testutil"
	"pgregory.net/rapid"
)

// Feature: yoimachi-platform, Property 10: Ordre topologique respecte les dépendances
//
// For any acyclic dependency graph, the topological order must guarantee that
// for each module M, all modules M depends on appear before M in the ordered list.
//
// **Validates: Requirement 5.2**
func TestProperty_P10_TopologicalOrderRespectsDependencies(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate an acyclic graph using the test utility generator.
		nodes := testutil.GenModuleDAG(t)

		// Convert GraphNodes to ResolvedModules for BuildGraph.
		modules := make([]*resolver.ResolvedModule, len(nodes))
		for i, node := range nodes {
			modules[i] = &resolver.ResolvedModule{
				Name:            node.Module,
				TerraformSource: "./terraform/docker",
				Requires:        node.Requires,
				Provides:        node.Provides,
			}
		}

		// Build the graph — should succeed since the input is acyclic.
		graph, err := BuildGraph(modules)
		if err != nil {
			t.Fatalf("BuildGraph failed on acyclic input: %v", err)
		}

		// Create a minimal workspace for Plan.
		workspace := &engine.NormalizedWorkspace{
			Name:        "test",
			Destination: "docker",
			Domain:      "test.local",
			App:         engine.AppConfig{},
			Env:         map[string]string{},
		}

		// Run Plan to get topological order.
		plan, err := Plan(graph, workspace)
		if err != nil {
			t.Fatalf("Plan failed: %v", err)
		}

		// Build a position map: module name → index in the ordered list.
		position := make(map[string]int, len(plan.Modules))
		for i, m := range plan.Modules {
			position[m.Name] = i
		}

		// Verify: for each module M, all modules in M's Requires that are
		// present in the graph must appear before M.
		for _, m := range plan.Modules {
			node := graph.Nodes[m.Name]
			for _, req := range node.Requires {
				if _, inGraph := graph.Nodes[req]; !inGraph {
					continue // External dependency, not in graph.
				}
				reqPos, ok := position[req]
				if !ok {
					t.Fatalf("module %q requires %q which is not in the plan output", m.Name, req)
				}
				myPos := position[m.Name]
				if reqPos >= myPos {
					t.Fatalf(
						"topological order violated: module %q (pos %d) requires %q (pos %d), but %q does not appear before %q",
						m.Name, myPos, req, reqPos, req, m.Name,
					)
				}
			}
		}
	})
}
