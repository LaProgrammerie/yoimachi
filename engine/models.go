package engine

// NormalizedModel est la représentation interne unifiée,
// indépendante du format source (v1 ou v2).
type NormalizedModel struct {
	SourceVersion int                          `yaml:"version"`
	Workspaces    map[string]*NormalizedWorkspace `yaml:"workspaces"`
}

// NormalizedWorkspace représente un workspace normalisé avec sa configuration complète.
type NormalizedWorkspace struct {
	Name        string                  `yaml:"name,omitempty"`
	Inherits    string                  `yaml:"inherits,omitempty"`
	Destination string                  `yaml:"destination,omitempty"`
	Domain      string                  `yaml:"domain,omitempty"`
	App         AppConfig               `yaml:"app,omitempty"`
	Services    map[string]*ServiceConfig `yaml:"services,omitempty"`
	Workers     map[string]*WorkerConfig  `yaml:"workers,omitempty"`
	Env         map[string]string        `yaml:"env,omitempty"`
}

// AppConfig décrit la configuration applicative d'un workspace.
type AppConfig struct {
	Type            string `yaml:"type,omitempty"`
	Runtime         string `yaml:"runtime,omitempty"`
	ApplicationPath string `yaml:"application_path,omitempty"`
	DocumentRoot    string `yaml:"document_root,omitempty"`
	Entrypoint      string `yaml:"entrypoint,omitempty"`
	PHPVersion      string `yaml:"php_version,omitempty"`
}

// ServiceConfig décrit un service optionnel (postgres, redis, etc.).
type ServiceConfig struct {
	Enabled bool              `yaml:"enabled"`
	Options map[string]string `yaml:"options,omitempty"`
}

// WorkerConfig décrit un worker (messenger, etc.).
type WorkerConfig struct {
	Replicas int               `yaml:"replicas,omitempty"`
	Options  map[string]string `yaml:"options,omitempty"`
}
