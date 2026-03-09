package planner

import (
	"strings"
	"testing"

	engine "github.com/yoimachi/engine"
	"github.com/yoimachi/engine/resolver"
)

// --- BuildGraph unit tests ---

func TestBuildGraph_SimpleDAG(t *testing.T) {
	modules := []*resolver.ResolvedModule{
		{Name: "network", TerraformSource: "./terraform/docker", Requires: nil, Provides: []string{"network"}},
		{Name: "web-php", TerraformSource: "./terraform/docker", Requires: []string{"network"}, Provides: []string{"http_endpoint"}},
		{Name: "traefik", TerraformSource: "./terraform/docker", Requires: []string{"network"}, Provides: []string{"reverse_proxy"}},
	}

	graph, err := BuildGraph(modules)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(graph.Nodes) != 3 {
		t.Errorf("expected 3 nodes, got %d", len(graph.Nodes))
	}

	for _, m := range modules {
		node, ok := graph.Nodes[m.Name]
		if !ok {
			t.Errorf("missing node %q", m.Name)
			continue
		}
		if node.Module != m.Name {
			t.Errorf("node.Module = %q, want %q", node.Module, m.Name)
		}
	}
}

func TestBuildGraph_EmptyModules(t *testing.T) {
	graph, err := BuildGraph(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(graph.Nodes) != 0 {
		t.Errorf("expected 0 nodes, got %d", len(graph.Nodes))
	}
}

func TestBuildGraph_SingleModule(t *testing.T) {
	modules := []*resolver.ResolvedModule{
		{Name: "network", TerraformSource: "./terraform/docker", Requires: nil, Provides: []string{"network"}},
	}

	graph, err := BuildGraph(modules)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(graph.Nodes) != 1 {
		t.Errorf("expected 1 node, got %d", len(graph.Nodes))
	}
}

func TestBuildGraph_CycleDetected(t *testing.T) {
	modules := []*resolver.ResolvedModule{
		{Name: "a", TerraformSource: "./a", Requires: []string{"b"}, Provides: []string{"a"}},
		{Name: "b", TerraformSource: "./b", Requires: []string{"c"}, Provides: []string{"b"}},
		{Name: "c", TerraformSource: "./c", Requires: []string{"a"}, Provides: []string{"c"}},
	}

	_, err := BuildGraph(modules)
	if err == nil {
		t.Fatal("expected cycle error, got nil")
	}
	if !strings.Contains(err.Error(), "circular dependency detected") {
		t.Errorf("expected cycle error message, got: %v", err)
	}
}

func TestBuildGraph_TwoNodeCycle(t *testing.T) {
	modules := []*resolver.ResolvedModule{
		{Name: "x", TerraformSource: "./x", Requires: []string{"y"}, Provides: []string{"x"}},
		{Name: "y", TerraformSource: "./y", Requires: []string{"x"}, Provides: []string{"y"}},
	}

	_, err := BuildGraph(modules)
	if err == nil {
		t.Fatal("expected cycle error, got nil")
	}
	if !strings.Contains(err.Error(), "circular dependency detected") {
		t.Errorf("expected cycle error message, got: %v", err)
	}
}

func TestBuildGraph_SelfCycle(t *testing.T) {
	modules := []*resolver.ResolvedModule{
		{Name: "a", TerraformSource: "./a", Requires: []string{"a"}, Provides: []string{"a"}},
	}

	_, err := BuildGraph(modules)
	if err == nil {
		t.Fatal("expected cycle error, got nil")
	}
	if !strings.Contains(err.Error(), "circular dependency detected") {
		t.Errorf("expected cycle error message, got: %v", err)
	}
}

func TestBuildGraph_ExternalDependencyIgnored(t *testing.T) {
	// A module requires something not in the graph — should not error.
	modules := []*resolver.ResolvedModule{
		{Name: "web-php", TerraformSource: "./terraform/docker", Requires: []string{"external-thing"}, Provides: []string{"http_endpoint"}},
	}

	graph, err := BuildGraph(modules)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(graph.Nodes) != 1 {
		t.Errorf("expected 1 node, got %d", len(graph.Nodes))
	}
}

// --- Plan unit tests ---

func TestPlan_SimpleTopologicalOrder(t *testing.T) {
	graph := &engine.DependencyGraph{
		Nodes: map[string]*engine.GraphNode{
			"network": {Module: "network", Requires: nil, Provides: []string{"network"}},
			"web-php": {Module: "web-php", Requires: []string{"network"}, Provides: []string{"http_endpoint"}},
		},
	}

	workspace := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		Domain:      "app.local",
		App: engine.AppConfig{
			PHPVersion:   "8.3",
			DocumentRoot: "public",
			Entrypoint:   "public/index.php",
		},
		Env: map[string]string{"APP_ENV": "dev"},
	}

	plan, err := Plan(graph, workspace)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// network must come before web-php.
	if len(plan.Modules) != 2 {
		t.Fatalf("expected 2 modules, got %d", len(plan.Modules))
	}

	posNetwork := -1
	posWebPHP := -1
	for i, m := range plan.Modules {
		if m.Name == "network" {
			posNetwork = i
		}
		if m.Name == "web-php" {
			posWebPHP = i
		}
	}

	if posNetwork == -1 || posWebPHP == -1 {
		t.Fatal("missing expected modules in plan")
	}
	if posNetwork >= posWebPHP {
		t.Errorf("network (pos %d) should come before web-php (pos %d)", posNetwork, posWebPHP)
	}
}

func TestPlan_DockerProvider(t *testing.T) {
	graph := &engine.DependencyGraph{
		Nodes: map[string]*engine.GraphNode{
			"network": {Module: "network", Requires: nil, Provides: []string{"network"}},
		},
	}

	workspace := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		Domain:      "app.local",
		App:         engine.AppConfig{},
		Env:         map[string]string{},
	}

	plan, err := Plan(graph, workspace)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(plan.Providers) != 1 {
		t.Fatalf("expected 1 provider, got %d", len(plan.Providers))
	}
	if plan.Providers[0].Name != "docker" {
		t.Errorf("expected docker provider, got %q", plan.Providers[0].Name)
	}
	if plan.Providers[0].Source != "kreuzwerker/docker" {
		t.Errorf("expected kreuzwerker/docker source, got %q", plan.Providers[0].Source)
	}
	if plan.Providers[0].Version != "~> 3.0" {
		t.Errorf("expected ~> 3.0 version, got %q", plan.Providers[0].Version)
	}
}

func TestPlan_AWSProvider(t *testing.T) {
	graph := &engine.DependencyGraph{
		Nodes: map[string]*engine.GraphNode{
			"web-php": {Module: "web-php", Requires: nil, Provides: []string{"http_endpoint"}},
		},
	}

	workspace := &engine.NormalizedWorkspace{
		Name:        "prod",
		Destination: "aws-lambda",
		Domain:      "app.example.com",
		App:         engine.AppConfig{},
		Env:         map[string]string{},
	}

	plan, err := Plan(graph, workspace)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(plan.Providers) != 1 {
		t.Fatalf("expected 1 provider, got %d", len(plan.Providers))
	}
	if plan.Providers[0].Name != "aws" {
		t.Errorf("expected aws provider, got %q", plan.Providers[0].Name)
	}
	if plan.Providers[0].Source != "hashicorp/aws" {
		t.Errorf("expected hashicorp/aws source, got %q", plan.Providers[0].Source)
	}
}

func TestPlan_VariablesPropagated(t *testing.T) {
	graph := &engine.DependencyGraph{
		Nodes: map[string]*engine.GraphNode{
			"web-php": {Module: "web-php", Requires: nil, Provides: []string{"http_endpoint"}},
		},
	}

	workspace := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		Domain:      "app.local",
		App: engine.AppConfig{
			PHPVersion:      "8.3",
			DocumentRoot:    "public",
			Entrypoint:      "public/index.php",
			ApplicationPath: "../application",
			Runtime:         "frankenphp",
		},
		Env: map[string]string{"APP_ENV": "dev"},
	}

	plan, err := Plan(graph, workspace)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(plan.Modules) != 1 {
		t.Fatalf("expected 1 module, got %d", len(plan.Modules))
	}

	m := plan.Modules[0]
	if m.Variables["php_version"] != "8.3" {
		t.Errorf("expected php_version=8.3, got %q", m.Variables["php_version"])
	}
	if m.Variables["document_root"] != "public" {
		t.Errorf("expected document_root=public, got %q", m.Variables["document_root"])
	}
	if m.Variables["domain"] != "app.local" {
		t.Errorf("expected domain=app.local, got %q", m.Variables["domain"])
	}
	if m.Variables["entrypoint"] != "public/index.php" {
		t.Errorf("expected entrypoint=public/index.php, got %q", m.Variables["entrypoint"])
	}
}

func TestPlan_EnvVarsPropagated(t *testing.T) {
	graph := &engine.DependencyGraph{
		Nodes: map[string]*engine.GraphNode{
			"web-php": {Module: "web-php", Requires: nil, Provides: []string{"http_endpoint"}},
		},
	}

	workspace := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		Domain:      "app.local",
		App:         engine.AppConfig{},
		Env:         map[string]string{"APP_ENV": "dev", "APP_DEBUG": "true"},
	}

	plan, err := Plan(graph, workspace)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if plan.Env["APP_ENV"] != "dev" {
		t.Errorf("expected APP_ENV=dev, got %q", plan.Env["APP_ENV"])
	}
	if plan.Env["APP_DEBUG"] != "true" {
		t.Errorf("expected APP_DEBUG=true, got %q", plan.Env["APP_DEBUG"])
	}
}

func TestPlan_EmptyGraph(t *testing.T) {
	graph := &engine.DependencyGraph{
		Nodes: map[string]*engine.GraphNode{},
	}

	workspace := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		Domain:      "app.local",
		App:         engine.AppConfig{},
		Env:         map[string]string{},
	}

	plan, err := Plan(graph, workspace)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(plan.Modules) != 0 {
		t.Errorf("expected 0 modules, got %d", len(plan.Modules))
	}
}

func TestPlan_DependsOnPopulated(t *testing.T) {
	graph := &engine.DependencyGraph{
		Nodes: map[string]*engine.GraphNode{
			"network": {Module: "network", Requires: nil, Provides: []string{"network"}},
			"web-php": {Module: "web-php", Requires: []string{"network"}, Provides: []string{"http_endpoint"}},
			"traefik": {Module: "traefik", Requires: []string{"network"}, Provides: []string{"reverse_proxy"}},
		},
	}

	workspace := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		Domain:      "app.local",
		App:         engine.AppConfig{},
		Env:         map[string]string{},
	}

	plan, err := Plan(graph, workspace)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, m := range plan.Modules {
		if m.Name == "web-php" {
			if len(m.DependsOn) != 1 || m.DependsOn[0] != "network" {
				t.Errorf("web-php DependsOn = %v, want [network]", m.DependsOn)
			}
		}
		if m.Name == "traefik" {
			if len(m.DependsOn) != 1 || m.DependsOn[0] != "network" {
				t.Errorf("traefik DependsOn = %v, want [network]", m.DependsOn)
			}
		}
		if m.Name == "network" {
			if len(m.DependsOn) != 0 {
				t.Errorf("network DependsOn = %v, want []", m.DependsOn)
			}
		}
	}
}

// --- Tests de propagation des variables par module (Exigences 6.5, 10.6) ---

func TestPlan_WebPHPReceivesUserVariables(t *testing.T) {
	// Vérifie que le module web-php reçoit les variables utilisateur (php_version, document_root, entrypoint, domain).
	graph := &engine.DependencyGraph{
		Nodes: map[string]*engine.GraphNode{
			"web-php": {Module: "web-php", Requires: nil, Provides: []string{"http_endpoint"}},
		},
	}

	workspace := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		Domain:      "app.local",
		App: engine.AppConfig{
			PHPVersion:      "8.3",
			DocumentRoot:    "public",
			Entrypoint:      "public/index.php",
			ApplicationPath: "../application",
			Runtime:         "frankenphp",
		},
		Env: map[string]string{},
	}

	plan, err := Plan(graph, workspace)
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	m := plan.Modules[0]
	expected := map[string]string{
		"php_version":      "8.3",
		"document_root":    "public",
		"entrypoint":       "public/index.php",
		"domain":           "app.local",
		"application_path": "../application",
		"runtime":          "frankenphp",
	}

	for k, v := range expected {
		if m.Variables[k] != v {
			t.Errorf("web-php: variable %s = %q, attendu %q", k, m.Variables[k], v)
		}
	}
}

func TestPlan_NetworkReceivesOnlyName(t *testing.T) {
	// Vérifie que le module network reçoit uniquement la variable name.
	graph := &engine.DependencyGraph{
		Nodes: map[string]*engine.GraphNode{
			"network": {Module: "network", Requires: nil, Provides: []string{"network"}},
		},
	}

	workspace := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		Domain:      "app.local",
		App: engine.AppConfig{
			PHPVersion:   "8.3",
			DocumentRoot: "public",
		},
		Env: map[string]string{},
	}

	plan, err := Plan(graph, workspace)
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	m := plan.Modules[0]
	if m.Variables["name"] != "local" {
		t.Errorf("network: variable name = %q, attendu %q", m.Variables["name"], "local")
	}
	// Le module network ne doit pas recevoir les variables applicatives.
	for _, forbidden := range []string{"php_version", "document_root", "entrypoint", "runtime"} {
		if _, ok := m.Variables[forbidden]; ok {
			t.Errorf("network: ne devrait pas avoir la variable %s", forbidden)
		}
	}
}

func TestPlan_TraefikReceivesNameAndDomain(t *testing.T) {
	// Vérifie que le module traefik reçoit name et domain.
	graph := &engine.DependencyGraph{
		Nodes: map[string]*engine.GraphNode{
			"traefik": {Module: "traefik", Requires: nil, Provides: []string{"reverse_proxy"}},
		},
	}

	workspace := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		Domain:      "app.local",
		App: engine.AppConfig{
			PHPVersion: "8.3",
		},
		Env: map[string]string{},
	}

	plan, err := Plan(graph, workspace)
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	m := plan.Modules[0]
	if m.Variables["name"] != "local" {
		t.Errorf("traefik: variable name = %q, attendu %q", m.Variables["name"], "local")
	}
	if m.Variables["domain"] != "app.local" {
		t.Errorf("traefik: variable domain = %q, attendu %q", m.Variables["domain"], "app.local")
	}
	// Traefik ne doit pas recevoir les variables applicatives PHP.
	if _, ok := m.Variables["php_version"]; ok {
		t.Error("traefik: ne devrait pas avoir la variable php_version")
	}
}

func TestPlan_ServiceModuleReceivesName(t *testing.T) {
	// Vérifie que les modules de service (postgres, redis) reçoivent le nom du workspace.
	for _, svcName := range []string{"postgres", "redis"} {
		t.Run(svcName, func(t *testing.T) {
			graph := &engine.DependencyGraph{
				Nodes: map[string]*engine.GraphNode{
					svcName: {Module: svcName, Requires: nil, Provides: []string{"database"}},
				},
			}

			workspace := &engine.NormalizedWorkspace{
				Name:        "local",
				Destination: "docker",
				Domain:      "app.local",
				App:         engine.AppConfig{PHPVersion: "8.3"},
				Env:         map[string]string{},
			}

			plan, err := Plan(graph, workspace)
			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}

			m := plan.Modules[0]
			if m.Variables["name"] != "local" {
				t.Errorf("%s: variable name = %q, attendu %q", svcName, m.Variables["name"], "local")
			}
			if _, ok := m.Variables["php_version"]; ok {
				t.Errorf("%s: ne devrait pas avoir la variable php_version", svcName)
			}
		})
	}
}

// --- Tests d'injection des env vars de service (Exigence 11.4) ---

func TestPlan_PostgresEnvVarsInjectedInWebPHP(t *testing.T) {
	// Vérifie que DATABASE_URL est injectée dans web-php quand postgres est activé.
	graph := &engine.DependencyGraph{
		Nodes: map[string]*engine.GraphNode{
			"network":  {Module: "network", Requires: nil, Provides: []string{"network"}},
			"web-php":  {Module: "web-php", Requires: []string{"network"}, Provides: []string{"http_endpoint"}},
			"postgres": {Module: "postgres", Requires: nil, Provides: []string{"database"}},
		},
	}

	workspace := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		Domain:      "app.local",
		App:         engine.AppConfig{PHPVersion: "8.3"},
		Services: map[string]*engine.ServiceConfig{
			"postgres": {Enabled: true},
		},
		Env: map[string]string{},
	}

	plan, err := Plan(graph, workspace)
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	// Trouver le module web-php dans le plan.
	var webPHP *engine.PlannedModule
	for i := range plan.Modules {
		if plan.Modules[i].Name == "web-php" {
			webPHP = &plan.Modules[i]
			break
		}
	}
	if webPHP == nil {
		t.Fatal("module web-php absent du plan")
	}

	if webPHP.Variables["DATABASE_URL"] == "" {
		t.Error("web-php: DATABASE_URL devrait être injectée quand postgres est activé")
	}
}

func TestPlan_RedisEnvVarsInjectedInWebPHP(t *testing.T) {
	// Vérifie que REDIS_URL est injectée dans web-php quand redis est activé.
	graph := &engine.DependencyGraph{
		Nodes: map[string]*engine.GraphNode{
			"web-php": {Module: "web-php", Requires: nil, Provides: []string{"http_endpoint"}},
			"redis":   {Module: "redis", Requires: nil, Provides: []string{"cache"}},
		},
	}

	workspace := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		Domain:      "app.local",
		App:         engine.AppConfig{PHPVersion: "8.3"},
		Services: map[string]*engine.ServiceConfig{
			"redis": {Enabled: true},
		},
		Env: map[string]string{},
	}

	plan, err := Plan(graph, workspace)
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	var webPHP *engine.PlannedModule
	for i := range plan.Modules {
		if plan.Modules[i].Name == "web-php" {
			webPHP = &plan.Modules[i]
			break
		}
	}
	if webPHP == nil {
		t.Fatal("module web-php absent du plan")
	}

	if webPHP.Variables["REDIS_URL"] == "" {
		t.Error("web-php: REDIS_URL devrait être injectée quand redis est activé")
	}
}

func TestPlan_BothServicesEnvVarsInjected(t *testing.T) {
	// Vérifie que DATABASE_URL et REDIS_URL sont injectées quand les deux services sont activés.
	graph := &engine.DependencyGraph{
		Nodes: map[string]*engine.GraphNode{
			"web-php":  {Module: "web-php", Requires: nil, Provides: []string{"http_endpoint"}},
			"postgres": {Module: "postgres", Requires: nil, Provides: []string{"database"}},
			"redis":    {Module: "redis", Requires: nil, Provides: []string{"cache"}},
		},
	}

	workspace := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		Domain:      "app.local",
		App:         engine.AppConfig{PHPVersion: "8.3"},
		Services: map[string]*engine.ServiceConfig{
			"postgres": {Enabled: true},
			"redis":    {Enabled: true},
		},
		Env: map[string]string{},
	}

	plan, err := Plan(graph, workspace)
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	var webPHP *engine.PlannedModule
	for i := range plan.Modules {
		if plan.Modules[i].Name == "web-php" {
			webPHP = &plan.Modules[i]
			break
		}
	}
	if webPHP == nil {
		t.Fatal("module web-php absent du plan")
	}

	if webPHP.Variables["DATABASE_URL"] == "" {
		t.Error("web-php: DATABASE_URL manquante")
	}
	if webPHP.Variables["REDIS_URL"] == "" {
		t.Error("web-php: REDIS_URL manquante")
	}
}

func TestPlan_DisabledServiceNoEnvVars(t *testing.T) {
	// Vérifie qu'aucune env var de service n'est injectée quand le service est désactivé.
	graph := &engine.DependencyGraph{
		Nodes: map[string]*engine.GraphNode{
			"web-php": {Module: "web-php", Requires: nil, Provides: []string{"http_endpoint"}},
		},
	}

	workspace := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		Domain:      "app.local",
		App:         engine.AppConfig{PHPVersion: "8.3"},
		Services: map[string]*engine.ServiceConfig{
			"postgres": {Enabled: false},
			"redis":    {Enabled: false},
		},
		Env: map[string]string{},
	}

	plan, err := Plan(graph, workspace)
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	m := plan.Modules[0]
	if _, ok := m.Variables["DATABASE_URL"]; ok {
		t.Error("web-php: DATABASE_URL ne devrait pas être injectée quand postgres est désactivé")
	}
	if _, ok := m.Variables["REDIS_URL"]; ok {
		t.Error("web-php: REDIS_URL ne devrait pas être injectée quand redis est désactivé")
	}
}

func TestPlan_NoServicesNoEnvVars(t *testing.T) {
	// Vérifie qu'aucune env var de service n'est injectée quand aucun service n'est configuré.
	graph := &engine.DependencyGraph{
		Nodes: map[string]*engine.GraphNode{
			"web-php": {Module: "web-php", Requires: nil, Provides: []string{"http_endpoint"}},
		},
	}

	workspace := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		Domain:      "app.local",
		App:         engine.AppConfig{PHPVersion: "8.3"},
		Env:         map[string]string{},
	}

	plan, err := Plan(graph, workspace)
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	m := plan.Modules[0]
	if _, ok := m.Variables["DATABASE_URL"]; ok {
		t.Error("web-php: DATABASE_URL ne devrait pas être présente sans services")
	}
	if _, ok := m.Variables["REDIS_URL"]; ok {
		t.Error("web-php: REDIS_URL ne devrait pas être présente sans services")
	}
}

func TestPlan_ServiceEnvVarsNotInjectedInOtherModules(t *testing.T) {
	// Vérifie que les env vars de service ne sont injectées que dans web-php, pas dans les autres modules.
	graph := &engine.DependencyGraph{
		Nodes: map[string]*engine.GraphNode{
			"network":  {Module: "network", Requires: nil, Provides: []string{"network"}},
			"web-php":  {Module: "web-php", Requires: []string{"network"}, Provides: []string{"http_endpoint"}},
			"postgres": {Module: "postgres", Requires: nil, Provides: []string{"database"}},
		},
	}

	workspace := &engine.NormalizedWorkspace{
		Name:        "local",
		Destination: "docker",
		Domain:      "app.local",
		App:         engine.AppConfig{PHPVersion: "8.3"},
		Services: map[string]*engine.ServiceConfig{
			"postgres": {Enabled: true},
		},
		Env: map[string]string{},
	}

	plan, err := Plan(graph, workspace)
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	for _, m := range plan.Modules {
		if m.Name == "web-php" {
			continue // web-php doit avoir DATABASE_URL
		}
		if _, ok := m.Variables["DATABASE_URL"]; ok {
			t.Errorf("module %s: DATABASE_URL ne devrait pas être injectée", m.Name)
		}
	}
}
