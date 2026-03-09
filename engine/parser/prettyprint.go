package parser

import (
	"bytes"
	"fmt"
	"sort"

	engine "github.com/yoimachi/engine"
	"gopkg.in/yaml.v3"
)

// PrettyPrint serializes a NormalizedModel to V2 YAML configuration bytes.
// Keys are ordered deterministically: version, workspaces, then each workspace alphabetically.
// If a workspace has Inherits set (pre-resolution), only fields differing from the parent are emitted.
func PrettyPrint(model *engine.NormalizedModel) ([]byte, error) {
	if model == nil {
		return nil, fmt.Errorf("cannot pretty-print nil model")
	}

	// Build the root YAML document node for full control over key ordering.
	doc := &yaml.Node{Kind: yaml.DocumentNode}
	root := &yaml.Node{Kind: yaml.MappingNode}
	doc.Content = append(doc.Content, root)

	// version: 2
	root.Content = append(root.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: "version", Tag: "!!str"},
		&yaml.Node{Kind: yaml.ScalarNode, Value: "2", Tag: "!!int"},
	)

	// workspaces:
	wsNode := &yaml.Node{Kind: yaml.MappingNode}
	root.Content = append(root.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: "workspaces", Tag: "!!str"},
		wsNode,
	)

	// Sort workspace names alphabetically.
	names := make([]string, 0, len(model.Workspaces))
	for name := range model.Workspaces {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		ws := model.Workspaces[name]
		wsMapping, err := serializeWorkspace(model, ws)
		if err != nil {
			return nil, fmt.Errorf("serializing workspace %q: %w", name, err)
		}
		wsNode.Content = append(wsNode.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: name, Tag: "!!str"},
			wsMapping,
		)
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, fmt.Errorf("encoding YAML: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("closing YAML encoder: %w", err)
	}

	return buf.Bytes(), nil
}

// serializeWorkspace builds a YAML mapping node for a single workspace.
// If the workspace has Inherits set, only fields differing from the parent are emitted.
func serializeWorkspace(model *engine.NormalizedModel, ws *engine.NormalizedWorkspace) (*yaml.Node, error) {
	m := &yaml.Node{Kind: yaml.MappingNode}

	var parent *engine.NormalizedWorkspace
	if ws.Inherits != "" {
		if p, ok := model.Workspaces[ws.Inherits]; ok {
			parent = p
		}
		// Always emit inherits field.
		addScalar(m, "inherits", ws.Inherits)
	}

	// destination
	if parent == nil || ws.Destination != parent.Destination {
		if ws.Destination != "" {
			addScalar(m, "destination", ws.Destination)
		}
	}

	// domain
	if parent == nil || ws.Domain != parent.Domain {
		if ws.Domain != "" {
			addScalar(m, "domain", ws.Domain)
		}
	}

	// app
	appNode := serializeApp(ws.App, parentApp(parent))
	if appNode != nil && len(appNode.Content) > 0 {
		m.Content = append(m.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: "app", Tag: "!!str"},
			appNode,
		)
	}

	// services
	svcNode := serializeServices(ws.Services, parentServices(parent))
	if svcNode != nil && len(svcNode.Content) > 0 {
		m.Content = append(m.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: "services", Tag: "!!str"},
			svcNode,
		)
	}

	// workers
	wrkNode := serializeWorkers(ws.Workers, parentWorkers(parent))
	if wrkNode != nil && len(wrkNode.Content) > 0 {
		m.Content = append(m.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: "workers", Tag: "!!str"},
			wrkNode,
		)
	}

	// env
	envNode := serializeEnv(ws.Env, parentEnv(parent))
	if envNode != nil && len(envNode.Content) > 0 {
		m.Content = append(m.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: "env", Tag: "!!str"},
			envNode,
		)
	}

	return m, nil
}

// parentApp returns the parent's AppConfig or a zero value.
func parentApp(parent *engine.NormalizedWorkspace) *engine.AppConfig {
	if parent == nil {
		return nil
	}
	return &parent.App
}

func parentServices(parent *engine.NormalizedWorkspace) map[string]*engine.ServiceConfig {
	if parent == nil {
		return nil
	}
	return parent.Services
}

func parentWorkers(parent *engine.NormalizedWorkspace) map[string]*engine.WorkerConfig {
	if parent == nil {
		return nil
	}
	return parent.Workers
}

func parentEnv(parent *engine.NormalizedWorkspace) map[string]string {
	if parent == nil {
		return nil
	}
	return parent.Env
}

// serializeApp builds a YAML mapping for AppConfig.
// Field order: type, runtime, application_path, document_root, entrypoint, php_version.
// If parentApp is provided, only differing fields are emitted.
func serializeApp(app engine.AppConfig, pApp *engine.AppConfig) *yaml.Node {
	m := &yaml.Node{Kind: yaml.MappingNode}

	type field struct {
		key      string
		childVal string
		parentVal string
	}

	fields := []field{
		{"type", app.Type, ""},
		{"runtime", app.Runtime, ""},
		{"application_path", app.ApplicationPath, ""},
		{"document_root", app.DocumentRoot, ""},
		{"entrypoint", app.Entrypoint, ""},
		{"php_version", app.PHPVersion, ""},
	}

	if pApp != nil {
		fields[0].parentVal = pApp.Type
		fields[1].parentVal = pApp.Runtime
		fields[2].parentVal = pApp.ApplicationPath
		fields[3].parentVal = pApp.DocumentRoot
		fields[4].parentVal = pApp.Entrypoint
		fields[5].parentVal = pApp.PHPVersion
	}

	for _, f := range fields {
		if f.childVal == "" {
			continue
		}
		if pApp != nil && f.childVal == f.parentVal {
			continue
		}
		addScalar(m, f.key, f.childVal)
	}

	return m
}

// serializeServices builds a YAML mapping for services.
func serializeServices(services map[string]*engine.ServiceConfig, parentSvc map[string]*engine.ServiceConfig) *yaml.Node {
	if len(services) == 0 {
		return nil
	}

	m := &yaml.Node{Kind: yaml.MappingNode}
	names := sortedKeys(services)

	for _, name := range names {
		svc := services[name]
		// Check if identical to parent
		if parentSvc != nil {
			if pSvc, ok := parentSvc[name]; ok && serviceEqual(svc, pSvc) {
				continue
			}
		}

		svcNode := &yaml.Node{Kind: yaml.MappingNode}
		addBool(svcNode, "enabled", svc.Enabled)

		if len(svc.Options) > 0 {
			optNode := &yaml.Node{Kind: yaml.MappingNode}
			for _, k := range sortedStringKeys(svc.Options) {
				addScalar(optNode, k, svc.Options[k])
			}
			svcNode.Content = append(svcNode.Content,
				&yaml.Node{Kind: yaml.ScalarNode, Value: "options", Tag: "!!str"},
				optNode,
			)
		}

		m.Content = append(m.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: name, Tag: "!!str"},
			svcNode,
		)
	}

	return m
}

// serializeWorkers builds a YAML mapping for workers.
func serializeWorkers(workers map[string]*engine.WorkerConfig, parentWrk map[string]*engine.WorkerConfig) *yaml.Node {
	if len(workers) == 0 {
		return nil
	}

	m := &yaml.Node{Kind: yaml.MappingNode}
	names := sortedKeys(workers)

	for _, name := range names {
		wrk := workers[name]
		if parentWrk != nil {
			if pWrk, ok := parentWrk[name]; ok && workerEqual(wrk, pWrk) {
				continue
			}
		}

		wrkNode := &yaml.Node{Kind: yaml.MappingNode}
		if wrk.Replicas > 0 {
			addScalar(wrkNode, "replicas", fmt.Sprintf("%d", wrk.Replicas))
			// Force integer tag
			wrkNode.Content[len(wrkNode.Content)-1].Tag = "!!int"
		}

		if len(wrk.Options) > 0 {
			optNode := &yaml.Node{Kind: yaml.MappingNode}
			for _, k := range sortedStringKeys(wrk.Options) {
				addScalar(optNode, k, wrk.Options[k])
			}
			wrkNode.Content = append(wrkNode.Content,
				&yaml.Node{Kind: yaml.ScalarNode, Value: "options", Tag: "!!str"},
				optNode,
			)
		}

		m.Content = append(m.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: name, Tag: "!!str"},
			wrkNode,
		)
	}

	return m
}

// serializeEnv builds a YAML mapping for env vars.
func serializeEnv(env map[string]string, parentEnvMap map[string]string) *yaml.Node {
	if len(env) == 0 {
		return nil
	}

	m := &yaml.Node{Kind: yaml.MappingNode}
	keys := sortedStringKeys(env)

	for _, k := range keys {
		v := env[k]
		if parentEnvMap != nil {
			if pv, ok := parentEnvMap[k]; ok && pv == v {
				continue
			}
		}
		addScalar(m, k, v)
	}

	return m
}

// addScalar appends a key-value pair of string scalars to a mapping node.
func addScalar(m *yaml.Node, key, value string) {
	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: key, Tag: "!!str"},
		&yaml.Node{Kind: yaml.ScalarNode, Value: value, Tag: "!!str"},
	)
}

// addBool appends a key-value pair with a boolean value to a mapping node.
func addBool(m *yaml.Node, key string, value bool) {
	boolStr := "false"
	if value {
		boolStr = "true"
	}
	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: key, Tag: "!!str"},
		&yaml.Node{Kind: yaml.ScalarNode, Value: boolStr, Tag: "!!bool"},
	)
}

// serviceEqual checks if two ServiceConfigs are identical.
func serviceEqual(a, b *engine.ServiceConfig) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a.Enabled != b.Enabled {
		return false
	}
	return mapsEqual(a.Options, b.Options)
}

// workerEqual checks if two WorkerConfigs are identical.
func workerEqual(a, b *engine.WorkerConfig) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a.Replicas != b.Replicas {
		return false
	}
	return mapsEqual(a.Options, b.Options)
}

// mapsEqual checks if two string maps are identical.
func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if bv, ok := b[k]; !ok || bv != v {
			return false
		}
	}
	return true
}

// sortedKeys returns sorted keys from a map[string]*T.
func sortedKeys[V any](m map[string]*V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// sortedStringKeys returns sorted keys from a map[string]string.
func sortedStringKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
