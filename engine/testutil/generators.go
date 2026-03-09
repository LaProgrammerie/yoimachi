package testutil

import (
	"fmt"

	"gopkg.in/yaml.v3"
	"pgregory.net/rapid"

	engine "github.com/yoimachi/engine"
)

// MVP constants used across generators.
var (
	MVPDestinations = []string{"docker", "aws-lambda"}
	MVPStackTypes   = []string{"symfony", "laravel", "php-api"}
	MVPRuntimes     = []string{"frankenphp", "bref-php"}
	MVPModules      = []string{"network", "web-php", "postgres", "redis", "traefik"}
	MVPPHPVersions  = []string{"8.1", "8.2", "8.3", "8.4"}
	MVPServices     = []string{"postgres", "redis"}
	MVPWorkers      = []string{"messenger", "scheduler"}
)

// genIdentifier generates a short lowercase identifier suitable for names.
func genIdentifier(t *rapid.T) string {
	return rapid.StringMatching(`[a-z][a-z0-9]{2,10}`).Draw(t, "identifier")
}

// genDomain generates a plausible domain name.
func genDomain(t *rapid.T) string {
	return rapid.StringMatching(`[a-z][a-z0-9]{1,8}\.(local|dev|com|io)`).Draw(t, "domain")
}

// genPath generates a plausible relative file path.
func genPath(t *rapid.T) string {
	return rapid.StringMatching(`[a-z][a-z0-9/]{2,15}`).Draw(t, "path")
}

// GenAppConfig generates a valid AppConfig with MVP values.
func GenAppConfig(t *rapid.T) engine.AppConfig {
	return engine.AppConfig{
		Type:            rapid.SampledFrom(MVPStackTypes).Draw(t, "app_type"),
		Runtime:         rapid.SampledFrom(MVPRuntimes).Draw(t, "runtime"),
		ApplicationPath: genPath(t),
		DocumentRoot:    rapid.SampledFrom([]string{"public", "web", "htdocs"}).Draw(t, "docroot"),
		Entrypoint:      rapid.SampledFrom([]string{"public/index.php", "index.php", "web/app.php"}).Draw(t, "entrypoint"),
		PHPVersion:      rapid.SampledFrom(MVPPHPVersions).Draw(t, "php_version"),
	}
}

// GenNormalizedWorkspace generates a single valid NormalizedWorkspace.
func GenNormalizedWorkspace(t *rapid.T) *engine.NormalizedWorkspace {
	ws := &engine.NormalizedWorkspace{
		Name:        genIdentifier(t),
		Destination: rapid.SampledFrom(MVPDestinations).Draw(t, "destination"),
		Domain:      genDomain(t),
		App:         GenAppConfig(t),
		Services:    make(map[string]*engine.ServiceConfig),
		Workers:     make(map[string]*engine.WorkerConfig),
		Env:         make(map[string]string),
	}

	// Optionally add services.
	numServices := rapid.IntRange(0, len(MVPServices)).Draw(t, "num_services")
	perm := rapid.Permutation(MVPServices)
	shuffled := perm.Draw(t, "service_perm")
	for i := 0; i < numServices; i++ {
		svc := shuffled[i]
		ws.Services[svc] = &engine.ServiceConfig{
			Enabled: rapid.Bool().Draw(t, "svc_enabled_"+svc),
			Options: make(map[string]string),
		}
	}

	// Optionally add workers.
	numWorkers := rapid.IntRange(0, len(MVPWorkers)).Draw(t, "num_workers")
	workerPerm := rapid.Permutation(MVPWorkers)
	shuffledWorkers := workerPerm.Draw(t, "worker_perm")
	for i := 0; i < numWorkers; i++ {
		w := shuffledWorkers[i]
		ws.Workers[w] = &engine.WorkerConfig{
			Replicas: rapid.IntRange(1, 4).Draw(t, "replicas_"+w),
			Options:  make(map[string]string),
		}
	}

	// Optionally add env vars.
	numEnv := rapid.IntRange(0, 3).Draw(t, "num_env")
	for i := 0; i < numEnv; i++ {
		key := rapid.SampledFrom([]string{"APP_ENV", "APP_DEBUG", "APP_SECRET", "DATABASE_URL"}).Draw(t, fmt.Sprintf("env_key_%d", i))
		val := rapid.SampledFrom([]string{"dev", "prod", "true", "false", "secret123"}).Draw(t, fmt.Sprintf("env_val_%d", i))
		ws.Env[key] = val
	}

	return ws
}

// GenNormalizedModel generates a valid NormalizedModel with 1-4 workspaces,
// valid destinations, and valid app types.
func GenNormalizedModel(t *rapid.T) *engine.NormalizedModel {
	numWorkspaces := rapid.IntRange(1, 4).Draw(t, "num_workspaces")
	workspaceNames := []string{"local", "dev", "staging", "prod"}

	model := &engine.NormalizedModel{
		SourceVersion: 2,
		Workspaces:    make(map[string]*engine.NormalizedWorkspace),
	}

	for i := 0; i < numWorkspaces; i++ {
		name := workspaceNames[i]
		ws := GenNormalizedWorkspace(t)
		ws.Name = name
		// First workspace has no inheritance; subsequent ones may inherit.
		if i > 0 && rapid.Bool().Draw(t, "inherits_"+name) {
			parentIdx := rapid.IntRange(0, i-1).Draw(t, "parent_idx_"+name)
			ws.Inherits = workspaceNames[parentIdx]
		}
		model.Workspaces[name] = ws
	}

	return model
}

// GenStackManifest generates a valid StackManifest.
func GenStackManifest(t *rapid.T) *engine.StackManifest {
	// Pick 1-2 destinations from MVP set.
	numDest := rapid.IntRange(1, len(MVPDestinations)).Draw(t, "num_dest")
	destPerm := rapid.Permutation(MVPDestinations)
	dests := destPerm.Draw(t, "dest_perm")[:numDest]

	// Pick 1-3 base modules.
	numBase := rapid.IntRange(1, 3).Draw(t, "num_base_modules")
	modPerm := rapid.Permutation(MVPModules)
	baseModules := modPerm.Draw(t, "base_mod_perm")[:numBase]

	sm := &engine.StackManifest{
		Name:                  rapid.SampledFrom(MVPStackTypes).Draw(t, "stack_name") + "-web",
		Kind:                  "stack",
		Description:           "Generated stack manifest for testing",
		SupportedDestinations: dests,
		Defaults:              engine.StackDefaults{App: GenAppConfig(t)},
		BaseModules:           baseModules,
		OptionalServices:      make(map[string]engine.OptionalServiceDef),
		OptionalWorkers:       make(map[string]engine.OptionalWorkerDef),
	}

	// Optionally add optional services.
	numOptSvc := rapid.IntRange(0, len(MVPServices)).Draw(t, "num_opt_svc")
	svcPerm := rapid.Permutation(MVPServices)
	shuffledSvc := svcPerm.Draw(t, "opt_svc_perm")
	for i := 0; i < numOptSvc; i++ {
		svc := shuffledSvc[i]
		sm.OptionalServices[svc] = engine.OptionalServiceDef{Module: svc}
	}

	// Optionally add optional workers.
	numOptWrk := rapid.IntRange(0, len(MVPWorkers)).Draw(t, "num_opt_wrk")
	wrkPerm := rapid.Permutation(MVPWorkers)
	shuffledWrk := wrkPerm.Draw(t, "opt_wrk_perm")
	for i := 0; i < numOptWrk; i++ {
		w := shuffledWrk[i]
		sm.OptionalWorkers[w] = engine.OptionalWorkerDef{Module: "worker-" + w}
	}

	return sm
}

// GenModuleManifest generates a valid ModuleManifest.
func GenModuleManifest(t *rapid.T) *engine.ModuleManifest {
	name := rapid.SampledFrom(MVPModules).Draw(t, "module_name")

	// Pick 1-2 destinations.
	numDest := rapid.IntRange(1, len(MVPDestinations)).Draw(t, "num_dest")
	destPerm := rapid.Permutation(MVPDestinations)
	dests := destPerm.Draw(t, "dest_perm")[:numDest]

	supportedDest := make(map[string]engine.DestinationSource)
	for _, d := range dests {
		supportedDest[d] = engine.DestinationSource{
			TerraformSource: fmt.Sprintf("./terraform/%s", d),
		}
	}

	// Optionally add requires/provides.
	numReq := rapid.IntRange(0, 2).Draw(t, "num_requires")
	requires := make([]string, 0, numReq)
	for i := 0; i < numReq; i++ {
		req := rapid.SampledFrom([]string{"network", "http_endpoint", "database"}).Draw(t, fmt.Sprintf("req_%d", i))
		requires = append(requires, req)
	}

	numProv := rapid.IntRange(0, 2).Draw(t, "num_provides")
	provides := make([]string, 0, numProv)
	for i := 0; i < numProv; i++ {
		prov := rapid.SampledFrom([]string{"http_endpoint", "database", "cache", "network"}).Draw(t, fmt.Sprintf("prov_%d", i))
		provides = append(provides, prov)
	}

	return &engine.ModuleManifest{
		Name:                  name,
		Kind:                  "module",
		Description:           fmt.Sprintf("Generated module manifest for %s", name),
		Inputs:                []string{"name", "domain"},
		Requires:              requires,
		Provides:              provides,
		SupportedDestinations: supportedDest,
	}
}

// GenCompositionPlan generates a valid CompositionPlan.
func GenCompositionPlan(t *rapid.T) *engine.CompositionPlan {
	dest := rapid.SampledFrom(MVPDestinations).Draw(t, "destination")

	// Generate 1-4 planned modules with valid dependency ordering.
	numModules := rapid.IntRange(1, 4).Draw(t, "num_modules")
	modPerm := rapid.Permutation(MVPModules)
	selectedModules := modPerm.Draw(t, "mod_perm")[:numModules]

	modules := make([]engine.PlannedModule, numModules)
	for i, name := range selectedModules {
		deps := make([]string, 0)
		// Only depend on modules that come earlier (ensures acyclicity).
		if i > 0 {
			numDeps := rapid.IntRange(0, i).Draw(t, fmt.Sprintf("num_deps_%d", i))
			for j := 0; j < numDeps; j++ {
				depIdx := rapid.IntRange(0, i-1).Draw(t, fmt.Sprintf("dep_idx_%d_%d", i, j))
				deps = append(deps, selectedModules[depIdx])
			}
		}

		modules[i] = engine.PlannedModule{
			Name:            name,
			TerraformSource: fmt.Sprintf("./modules/%s/terraform/%s", name, dest),
			Variables:       map[string]string{"name": name, "domain": "app.local"},
			DependsOn:       deps,
		}
	}

	// Provider config based on destination.
	var providers []engine.ProviderConfig
	switch dest {
	case "docker":
		providers = []engine.ProviderConfig{{
			Name:    "docker",
			Source:  "kreuzwerker/docker",
			Version: "~> 3.0",
		}}
	case "aws-lambda":
		providers = []engine.ProviderConfig{{
			Name:    "aws",
			Source:  "hashicorp/aws",
			Version: "~> 5.0",
		}}
	}

	return &engine.CompositionPlan{
		Workspace:   genIdentifier(t),
		Destination: dest,
		Domain:      genDomain(t),
		Modules:     modules,
		Providers:   providers,
		Env:         map[string]string{"APP_ENV": rapid.SampledFrom([]string{"dev", "prod"}).Draw(t, "app_env")},
	}
}

// GenModuleDAG generates an acyclic graph of GraphNode modules.
// Acyclicity is guaranteed by only allowing dependencies on modules
// that come earlier in the generated list.
func GenModuleDAG(t *rapid.T) []*engine.GraphNode {
	numNodes := rapid.IntRange(2, 5).Draw(t, "num_nodes")
	modPerm := rapid.Permutation(MVPModules)
	selectedModules := modPerm.Draw(t, "mod_perm")[:numNodes]

	nodes := make([]*engine.GraphNode, numNodes)
	for i, name := range selectedModules {
		requires := make([]string, 0)
		provides := make([]string, 0)

		// Only require modules that come earlier in the list (acyclicity).
		if i > 0 {
			numReq := rapid.IntRange(0, i).Draw(t, fmt.Sprintf("dag_req_%d", i))
			for j := 0; j < numReq; j++ {
				reqIdx := rapid.IntRange(0, i-1).Draw(t, fmt.Sprintf("dag_req_idx_%d_%d", i, j))
				requires = append(requires, selectedModules[reqIdx])
			}
		}

		// Each module provides at least its own name as a capability.
		provides = append(provides, name)
		if rapid.Bool().Draw(t, fmt.Sprintf("extra_provides_%d", i)) {
			prov := rapid.SampledFrom([]string{"http_endpoint", "database", "cache", "network"}).Draw(t, fmt.Sprintf("prov_%d", i))
			provides = append(provides, prov)
		}

		nodes[i] = &engine.GraphNode{
			Module:   name,
			Requires: requires,
			Provides: provides,
		}
	}

	return nodes
}

// GenV1Config generates valid V1 YAML config bytes.
// V1 format: top-level keys are workspace names, each with provider/domain/modules.
func GenV1Config(t *rapid.T) []byte {
	numWorkspaces := rapid.IntRange(1, 3).Draw(t, "num_ws")
	wsNames := []string{"default", "dev", "prod"}

	config := make(map[string]interface{})
	for i := 0; i < numWorkspaces; i++ {
		name := wsNames[i]
		provider := rapid.SampledFrom([]string{"docker", "aws"}).Draw(t, "provider_"+name)
		domain := genDomain(t)

		modules := map[string]interface{}{
			"function-php": map[string]string{
				"name":             genIdentifier(t),
				"application-path": "../application",
				"document-root":    "public",
				"handler":          "public/index.php",
				"php-version":      rapid.SampledFrom(MVPPHPVersions).Draw(t, "php_ver_"+name),
			},
		}

		ws := map[string]interface{}{
			"provider": provider,
			"domain":   domain,
			"modules":  modules,
		}
		config[name] = ws
	}

	data, err := yaml.Marshal(config)
	if err != nil {
		t.Fatalf("failed to marshal V1 config: %v", err)
	}
	return data
}

// GenV2Config generates valid V2 YAML config bytes.
func GenV2Config(t *rapid.T) []byte {
	model := GenNormalizedModel(t)

	// Build the YAML structure manually to match V2 format.
	workspaces := make(map[string]interface{})
	for name, ws := range model.Workspaces {
		wsMap := map[string]interface{}{
			"destination": ws.Destination,
			"domain":      ws.Domain,
			"app": map[string]string{
				"type":             ws.App.Type,
				"runtime":          ws.App.Runtime,
				"application_path": ws.App.ApplicationPath,
				"document_root":    ws.App.DocumentRoot,
				"entrypoint":       ws.App.Entrypoint,
				"php_version":      ws.App.PHPVersion,
			},
		}

		if ws.Inherits != "" {
			wsMap["inherits"] = ws.Inherits
		}

		if len(ws.Services) > 0 {
			services := make(map[string]interface{})
			for svcName, svc := range ws.Services {
				services[svcName] = map[string]interface{}{
					"enabled": svc.Enabled,
				}
			}
			wsMap["services"] = services
		}

		if len(ws.Workers) > 0 {
			workers := make(map[string]interface{})
			for wName, w := range ws.Workers {
				workers[wName] = map[string]interface{}{
					"replicas": w.Replicas,
				}
			}
			wsMap["workers"] = workers
		}

		if len(ws.Env) > 0 {
			wsMap["env"] = ws.Env
		}

		workspaces[name] = wsMap
	}

	config := map[string]interface{}{
		"version":    2,
		"workspaces": workspaces,
	}

	data, err := yaml.Marshal(config)
	if err != nil {
		t.Fatalf("failed to marshal V2 config: %v", err)
	}
	return data
}

// GenInvalidConfig generates a config with known validation errors.
// It returns the YAML bytes and the expected ValidationErrors.
// The numErrors parameter controls how many errors to inject (clamped to 1-4).
func GenInvalidConfig(t *rapid.T, numErrors int) ([]byte, []engine.ValidationError) {
	if numErrors < 1 {
		numErrors = 1
	}
	if numErrors > 4 {
		numErrors = 4
	}

	// Start with a valid V2 config structure with one workspace.
	wsName := genIdentifier(t)
	wsMap := map[string]interface{}{
		"destination": rapid.SampledFrom(MVPDestinations).Draw(t, "dest"),
		"domain":      genDomain(t),
		"app": map[string]string{
			"type":             rapid.SampledFrom(MVPStackTypes).Draw(t, "type"),
			"runtime":          rapid.SampledFrom(MVPRuntimes).Draw(t, "runtime"),
			"application_path": genPath(t),
			"document_root":    "public",
			"entrypoint":       "public/index.php",
			"php_version":      "8.3",
		},
	}

	var errors []engine.ValidationError

	// Error injection strategies — pick from available strategies.
	type errorStrategy struct {
		name  string
		apply func()
	}

	strategies := []errorStrategy{
		{
			name: "missing_destination",
			apply: func() {
				delete(wsMap, "destination")
				errors = append(errors, engine.ValidationError{
					Path:      fmt.Sprintf("workspaces.%s.destination", wsName),
					Message:   "missing required field: destination",
					Workspace: wsName,
				})
			},
		},
		{
			name: "missing_app_type",
			apply: func() {
				appMap := wsMap["app"].(map[string]string)
				delete(appMap, "type")
				errors = append(errors, engine.ValidationError{
					Path:      fmt.Sprintf("workspaces.%s.app.type", wsName),
					Message:   "missing required field: app.type",
					Workspace: wsName,
				})
			},
		},
		{
			name: "missing_domain",
			apply: func() {
				delete(wsMap, "domain")
				errors = append(errors, engine.ValidationError{
					Path:      fmt.Sprintf("workspaces.%s.domain", wsName),
					Message:   "missing required field: domain",
					Workspace: wsName,
				})
			},
		},
		{
			name: "missing_app_runtime",
			apply: func() {
				appMap := wsMap["app"].(map[string]string)
				delete(appMap, "runtime")
				errors = append(errors, engine.ValidationError{
					Path:      fmt.Sprintf("workspaces.%s.app.runtime", wsName),
					Message:   "missing required field: app.runtime",
					Workspace: wsName,
				})
			},
		},
	}

	// Shuffle and pick numErrors strategies.
	perm := rapid.Permutation(strategies)
	shuffled := perm.Draw(t, "error_strategies")
	for i := 0; i < numErrors; i++ {
		shuffled[i].apply()
	}

	config := map[string]interface{}{
		"version": 2,
		"workspaces": map[string]interface{}{
			wsName: wsMap,
		},
	}

	data, err := yaml.Marshal(config)
	if err != nil {
		t.Fatalf("failed to marshal invalid config: %v", err)
	}
	return data, errors
}
