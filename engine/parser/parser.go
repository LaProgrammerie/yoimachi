package parser

import (
	"fmt"
	"os"

	engine "github.com/yoimachi/engine"
	"gopkg.in/yaml.v3"
)

// Parse reads a YAML file and returns a NormalizedModel.
// Detects v1 (no version field) or v2 (version: 2) automatically.
func Parse(filePath string) (*engine.NormalizedModel, error) {
	content, err := readConfigurationFile(filePath)
	if err != nil {
		return nil, &engine.YoimachiError{
			Phase:   "parsing",
			Code:    "FILE_READ_ERROR",
			File:    filePath,
			Message: fmt.Sprintf("failed to read configuration file: %v", err),
		}
	}

	model, err := ParseBytes(content)
	if err != nil {
		// If it's already a YoimachiError, enrich with file info
		if ye, ok := err.(*engine.YoimachiError); ok {
			if ye.File == "" {
				ye.File = filePath
			}
			return nil, ye
		}
		return nil, &engine.YoimachiError{
			Phase:   "parsing",
			Code:    "PARSE_ERROR",
			File:    filePath,
			Message: err.Error(),
		}
	}
	return model, nil
}

// ParseBytes parses raw YAML content and returns a NormalizedModel.
func ParseBytes(content []byte) (*engine.NormalizedModel, error) {
	version, err := detectVersion(content)
	if err != nil {
		return nil, err
	}

	switch version {
	case 2:
		model, err := parseV2(content)
		if err != nil {
			return nil, err
		}
		if err := ResolveInheritance(model); err != nil {
			return nil, err
		}
		return model, nil
	case 1:
		return parseV1(content)
	default:
		return nil, &engine.YoimachiError{
			Phase:   "parsing",
			Code:    "UNSUPPORTED_VERSION",
			Message: fmt.Sprintf("unsupported configuration version: %d", version),
			Hint:    "supported versions: 2",
		}
	}
}

// readConfigurationFile reads a file and returns its content as bytes.
// Replaces the log.Fatal pattern from the existing V1 parser with proper error returns.
func readConfigurationFile(filePath string) ([]byte, error) {
	return os.ReadFile(filePath)
}

// detectVersion inspects raw YAML to determine the config format version.
// Returns 2 for V2 (version: 2 present), 1 for V1 (no version field).
func detectVersion(content []byte) (int, error) {
	var raw map[string]interface{}
	if err := yaml.Unmarshal(content, &raw); err != nil {
		return 0, &engine.YoimachiError{
			Phase:   "parsing",
			Code:    "YAML_SYNTAX",
			Message: fmt.Sprintf("invalid YAML syntax: %v", err),
		}
	}

	v, ok := raw["version"]
	if !ok {
		// No version field → V1 format
		return 1, nil
	}

	// version field exists — check its value
	switch val := v.(type) {
	case int:
		return val, nil
	case float64:
		return int(val), nil
	default:
		return 0, &engine.YoimachiError{
			Phase:   "parsing",
			Code:    "INVALID_VERSION",
			Path:    "version",
			Message: fmt.Sprintf("version field must be an integer, got %T: %v", v, v),
		}
	}
}

// v2RawConfig is the internal YAML struct for V2 format parsing.
type v2RawConfig struct {
	Version    int                          `yaml:"version"`
	Workspaces map[string]*v2RawWorkspace   `yaml:"workspaces"`
}

// v2RawWorkspace maps the V2 YAML workspace structure.
type v2RawWorkspace struct {
	Inherits    string                       `yaml:"inherits,omitempty"`
	Destination string                       `yaml:"destination,omitempty"`
	Domain      string                       `yaml:"domain,omitempty"`
	App         *v2RawApp                    `yaml:"app,omitempty"`
	Services    map[string]*v2RawService     `yaml:"services,omitempty"`
	Workers     map[string]*v2RawWorker      `yaml:"workers,omitempty"`
	Env         map[string]string            `yaml:"env,omitempty"`
}

// v2RawApp maps the V2 YAML app configuration.
type v2RawApp struct {
	Type            string `yaml:"type,omitempty"`
	Runtime         string `yaml:"runtime,omitempty"`
	ApplicationPath string `yaml:"application_path,omitempty"`
	DocumentRoot    string `yaml:"document_root,omitempty"`
	Entrypoint      string `yaml:"entrypoint,omitempty"`
	PHPVersion      string `yaml:"php_version,omitempty"`
}

// v2RawService maps a V2 YAML service entry.
type v2RawService struct {
	Enabled bool              `yaml:"enabled"`
	Options map[string]string `yaml:"options,omitempty"`
}

// v2RawWorker maps a V2 YAML worker entry.
type v2RawWorker struct {
	Replicas int               `yaml:"replicas,omitempty"`
	Options  map[string]string `yaml:"options,omitempty"`
}

// parseV2 parses V2 YAML content into a NormalizedModel.
func parseV2(content []byte) (*engine.NormalizedModel, error) {
	var raw v2RawConfig
	if err := yaml.Unmarshal(content, &raw); err != nil {
		return nil, &engine.YoimachiError{
			Phase:   "parsing",
			Code:    "YAML_SYNTAX",
			Message: fmt.Sprintf("failed to parse V2 configuration: %v", err),
		}
	}

	if raw.Workspaces == nil || len(raw.Workspaces) == 0 {
		return nil, &engine.YoimachiError{
			Phase:   "parsing",
			Code:    "MISSING_FIELD",
			Path:    "workspaces",
			Message: "V2 configuration must contain at least one workspace under 'workspaces'",
		}
	}

	model := &engine.NormalizedModel{
		SourceVersion: 2,
		Workspaces:    make(map[string]*engine.NormalizedWorkspace, len(raw.Workspaces)),
	}

	for name, ws := range raw.Workspaces {
		normalized, err := convertV2Workspace(name, ws)
		if err != nil {
			return nil, err
		}
		model.Workspaces[name] = normalized
	}

	return model, nil
}

// convertV2Workspace converts a raw V2 workspace to a NormalizedWorkspace.
func convertV2Workspace(name string, raw *v2RawWorkspace) (*engine.NormalizedWorkspace, error) {
	if raw == nil {
		return nil, &engine.YoimachiError{
			Phase:     "parsing",
			Code:      "EMPTY_WORKSPACE",
			Path:      fmt.Sprintf("workspaces.%s", name),
			Workspace: name,
			Message:   fmt.Sprintf("workspace '%s' is empty", name),
		}
	}

	ws := &engine.NormalizedWorkspace{
		Name:        name,
		Inherits:    raw.Inherits,
		Destination: raw.Destination,
		Domain:      raw.Domain,
		Env:         raw.Env,
	}

	// Convert app config
	if raw.App != nil {
		ws.App = engine.AppConfig{
			Type:            raw.App.Type,
			Runtime:         raw.App.Runtime,
			ApplicationPath: raw.App.ApplicationPath,
			DocumentRoot:    raw.App.DocumentRoot,
			Entrypoint:      raw.App.Entrypoint,
			PHPVersion:      raw.App.PHPVersion,
		}
	}

	// Convert services
	if raw.Services != nil {
		ws.Services = make(map[string]*engine.ServiceConfig, len(raw.Services))
		for svcName, svc := range raw.Services {
			if svc == nil {
				ws.Services[svcName] = &engine.ServiceConfig{}
				continue
			}
			ws.Services[svcName] = &engine.ServiceConfig{
				Enabled: svc.Enabled,
				Options: svc.Options,
			}
		}
	}

	// Convert workers
	if raw.Workers != nil {
		ws.Workers = make(map[string]*engine.WorkerConfig, len(raw.Workers))
		for wName, w := range raw.Workers {
			if w == nil {
				ws.Workers[wName] = &engine.WorkerConfig{}
				continue
			}
			ws.Workers[wName] = &engine.WorkerConfig{
				Replicas: w.Replicas,
				Options:  w.Options,
			}
		}
	}

	return ws, nil
}
