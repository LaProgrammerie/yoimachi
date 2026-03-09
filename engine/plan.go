package engine

// CompositionPlan décrit l'ensemble des fichiers Terraform à générer
// pour un workspace donné, avec les modules ordonnés par tri topologique.
type CompositionPlan struct {
	Workspace   string
	Destination string
	Domain      string
	Modules     []PlannedModule
	Providers   []ProviderConfig
	Env         map[string]string
}

// PlannedModule représente un module résolu prêt à être généré en Terraform.
type PlannedModule struct {
	Name            string
	TerraformSource string
	Variables       map[string]string
	DependsOn       []string
}

// ProviderConfig décrit un provider Terraform à configurer.
type ProviderConfig struct {
	Name    string
	Source  string
	Version string
}
