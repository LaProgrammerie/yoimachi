package parser

import (
	"fmt"

	engine "github.com/yoimachi/engine"
	"gopkg.in/yaml.v3"
)

// v1Workspace maps the V1 YAML workspace structure.
// Reuses the pattern from engine/src/parser.go: type Workspace struct.
type v1Workspace struct {
	Provider string                       `yaml:"provider"`
	Domain   string                       `yaml:"domain"`
	Modules  map[string]map[string]string `yaml:"modules"`
}

// parseV1 parses V1 YAML content (no version field) into a NormalizedModel.
// V1 format: top-level keys are workspace names, each with provider/domain/modules.
func parseV1(content []byte) (*engine.NormalizedModel, error) {
	var raw map[string]v1Workspace
	if err := yaml.Unmarshal(content, &raw); err != nil {
		return nil, &engine.YoimachiError{
			Phase:   "parsing",
			Code:    "YAML_SYNTAX",
			Message: fmt.Sprintf("failed to parse V1 configuration: %v", err),
		}
	}

	if len(raw) == 0 {
		return nil, &engine.YoimachiError{
			Phase:   "parsing",
			Code:    "MISSING_FIELD",
			Message: "V1 configuration must contain at least one workspace",
		}
	}

	model := &engine.NormalizedModel{
		SourceVersion: 1,
		Workspaces:    make(map[string]*engine.NormalizedWorkspace, len(raw)),
	}

	for name, ws := range raw {
		normalized := convertV1Workspace(name, &ws)
		model.Workspaces[name] = normalized
	}

	return model, nil
}

// mapV1Provider maps V1 provider names to NormalizedModel destination names.
// "docker" → "docker", "aws" → "aws-lambda"
func mapV1Provider(provider string) string {
	switch provider {
	case "aws":
		return "aws-lambda"
	default:
		return provider
	}
}

// convertV1Workspace converts a V1 workspace to a NormalizedWorkspace.
// Maps provider → destination, modules → app/services structure.
func convertV1Workspace(name string, ws *v1Workspace) *engine.NormalizedWorkspace {
	normalized := &engine.NormalizedWorkspace{
		Name:        name,
		Destination: mapV1Provider(ws.Provider),
		Domain:      ws.Domain,
	}

	// Map modules to app config and services.
	if ws.Modules != nil {
		if phpModule, ok := ws.Modules["function-php"]; ok {
			normalized.App = mapV1FunctionPHP(phpModule)
		}

		// Map other modules (non function-php) to services.
		services := make(map[string]*engine.ServiceConfig)
		for modName, modConfig := range ws.Modules {
			if modName == "function-php" {
				continue
			}
			svc := &engine.ServiceConfig{
				Enabled: true,
				Options: make(map[string]string),
			}
			for k, v := range modConfig {
				svc.Options[k] = v
			}
			services[modName] = svc
		}
		if len(services) > 0 {
			normalized.Services = services
		}
	}

	return normalized
}

// mapV1FunctionPHP maps V1 function-php module config to AppConfig.
// V1 field → NormalizedModel field:
//   - name → kept as-is (no direct mapping, used for identification)
//   - application-path → ApplicationPath
//   - document-root → DocumentRoot
//   - handler → Entrypoint
//   - php-version → PHPVersion
//   - subdomain → ignored for MVP
//
// Default app type for function-php is "symfony".
func mapV1FunctionPHP(module map[string]string) engine.AppConfig {
	app := engine.AppConfig{
		Type: "symfony", // default type for function-php modules
	}

	if v, ok := module["application-path"]; ok {
		app.ApplicationPath = v
	}
	if v, ok := module["document-root"]; ok {
		app.DocumentRoot = v
	}
	if v, ok := module["handler"]; ok {
		app.Entrypoint = v
	}
	if v, ok := module["php-version"]; ok {
		app.PHPVersion = v
	}

	return app
}
