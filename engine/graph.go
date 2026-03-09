package engine

// DependencyGraph représente le graphe de dépendances entre modules.
type DependencyGraph struct {
	Nodes map[string]*GraphNode
}

// GraphNode représente un nœud dans le graphe de dépendances.
type GraphNode struct {
	Module   string
	Requires []string
	Provides []string
}
