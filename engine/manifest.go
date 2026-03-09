package engine

// StackManifest décrit l'identité d'une stack, ses modules de base,
// services optionnels, workers, défauts et destinations supportées.
type StackManifest struct {
	Name                  string                        `yaml:"name"`
	Kind                  string                        `yaml:"kind"`
	Description           string                        `yaml:"description"`
	SupportedDestinations []string                      `yaml:"supported_destinations"`
	Defaults              StackDefaults                 `yaml:"defaults"`
	BaseModules           []string                      `yaml:"base_modules"`
	OptionalServices      map[string]OptionalServiceDef `yaml:"optional_services,omitempty"`
	OptionalWorkers       map[string]OptionalWorkerDef  `yaml:"optional_workers,omitempty"`
}

// StackDefaults contient les valeurs par défaut d'une stack,
// avec la configuration app imbriquée.
type StackDefaults struct {
	App AppConfig `yaml:"app"`
}

// OptionalServiceDef référence le module associé à un service optionnel.
type OptionalServiceDef struct {
	Module string `yaml:"module"`
}

// OptionalWorkerDef référence le module associé à un worker optionnel.
type OptionalWorkerDef struct {
	Module string `yaml:"module"`
}

// ModuleManifest décrit ce qu'un module fait, ses dépendances,
// ce qu'il fournit, et les chemins Terraform par destination.
type ModuleManifest struct {
	Name                  string                       `yaml:"name"`
	Kind                  string                       `yaml:"kind"`
	Description           string                       `yaml:"description"`
	Inputs                []string                     `yaml:"inputs,omitempty"`
	Requires              []string                     `yaml:"requires,omitempty"`
	Provides              []string                     `yaml:"provides,omitempty"`
	SupportedDestinations map[string]DestinationSource `yaml:"supported_destinations"`
}

// DestinationSource contient le chemin vers la source Terraform pour une destination.
type DestinationSource struct {
	TerraformSource string `yaml:"terraform_source"`
}
