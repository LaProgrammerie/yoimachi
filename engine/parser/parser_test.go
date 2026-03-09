package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseV2File(t *testing.T) {
	model, err := Parse(filepath.Join("testdata", "v2_config.yaml"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if model.SourceVersion != 2 {
		t.Errorf("expected SourceVersion=2, got %d", model.SourceVersion)
	}

	if len(model.Workspaces) != 2 {
		t.Fatalf("expected 2 workspaces, got %d", len(model.Workspaces))
	}

	// Check "local" workspace
	local, ok := model.Workspaces["local"]
	if !ok {
		t.Fatal("expected 'local' workspace")
	}
	if local.Name != "local" {
		t.Errorf("expected Name='local', got %q", local.Name)
	}
	if local.Destination != "docker" {
		t.Errorf("expected Destination='docker', got %q", local.Destination)
	}
	if local.Domain != "app.local" {
		t.Errorf("expected Domain='app.local', got %q", local.Domain)
	}
	if local.App.Type != "symfony" {
		t.Errorf("expected App.Type='symfony', got %q", local.App.Type)
	}
	if local.App.Runtime != "frankenphp" {
		t.Errorf("expected App.Runtime='frankenphp', got %q", local.App.Runtime)
	}
	if local.App.ApplicationPath != "../application" {
		t.Errorf("expected App.ApplicationPath='../application', got %q", local.App.ApplicationPath)
	}
	if local.App.DocumentRoot != "public" {
		t.Errorf("expected App.DocumentRoot='public', got %q", local.App.DocumentRoot)
	}
	if local.App.Entrypoint != "public/index.php" {
		t.Errorf("expected App.Entrypoint='public/index.php', got %q", local.App.Entrypoint)
	}
	if local.App.PHPVersion != "8.3" {
		t.Errorf("expected App.PHPVersion='8.3', got %q", local.App.PHPVersion)
	}

	// Check services
	if len(local.Services) != 2 {
		t.Fatalf("expected 2 services, got %d", len(local.Services))
	}
	pg, ok := local.Services["postgres"]
	if !ok {
		t.Fatal("expected 'postgres' service")
	}
	if !pg.Enabled {
		t.Error("expected postgres.Enabled=true")
	}
	redis, ok := local.Services["redis"]
	if !ok {
		t.Fatal("expected 'redis' service")
	}
	if !redis.Enabled {
		t.Error("expected redis.Enabled=true")
	}

	// Check workers
	if len(local.Workers) != 1 {
		t.Fatalf("expected 1 worker, got %d", len(local.Workers))
	}
	messenger, ok := local.Workers["messenger"]
	if !ok {
		t.Fatal("expected 'messenger' worker")
	}
	if messenger.Replicas != 1 {
		t.Errorf("expected messenger.Replicas=1, got %d", messenger.Replicas)
	}

	// Check env
	if local.Env["APP_ENV"] != "dev" {
		t.Errorf("expected APP_ENV='dev', got %q", local.Env["APP_ENV"])
	}

	// Check "prod" workspace (inheritance is resolved, so Inherits is cleared)
	prod, ok := model.Workspaces["prod"]
	if !ok {
		t.Fatal("expected 'prod' workspace")
	}
	if prod.Name != "prod" {
		t.Errorf("expected Name='prod', got %q", prod.Name)
	}
	if prod.Inherits != "" {
		t.Errorf("expected Inherits='' (cleared after resolution), got %q", prod.Inherits)
	}
	if prod.Destination != "aws-lambda" {
		t.Errorf("expected Destination='aws-lambda', got %q", prod.Destination)
	}
	if prod.Domain != "app.example.com" {
		t.Errorf("expected Domain='app.example.com', got %q", prod.Domain)
	}
	if prod.App.Runtime != "bref-php" {
		t.Errorf("expected App.Runtime='bref-php', got %q", prod.App.Runtime)
	}
	// Inherited fields from local
	if prod.App.Type != "symfony" {
		t.Errorf("expected App.Type='symfony' (inherited from local), got %q", prod.App.Type)
	}
	if prod.App.PHPVersion != "8.3" {
		t.Errorf("expected App.PHPVersion='8.3' (inherited from local), got %q", prod.App.PHPVersion)
	}
	if prod.Env["APP_ENV"] != "prod" {
		t.Errorf("expected APP_ENV='prod', got %q", prod.Env["APP_ENV"])
	}
}

func TestParseBytesV2(t *testing.T) {
	yaml := []byte(`version: 2
workspaces:
  dev:
    destination: docker
    domain: dev.local
    app:
      type: symfony
      runtime: frankenphp
`)
	model, err := ParseBytes(yaml)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if model.SourceVersion != 2 {
		t.Errorf("expected SourceVersion=2, got %d", model.SourceVersion)
	}
	if len(model.Workspaces) != 1 {
		t.Fatalf("expected 1 workspace, got %d", len(model.Workspaces))
	}
	dev := model.Workspaces["dev"]
	if dev.Destination != "docker" {
		t.Errorf("expected Destination='docker', got %q", dev.Destination)
	}
}

func TestParseBytesV1Detection(t *testing.T) {
	// V1 format: no version field, top-level keys are workspace names
	yamlContent := []byte(`default:
  provider: docker
  domain: app.local
  modules:
    function-php:
      name: myapp
      application-path: ../application
      document-root: public
      handler: public/index.php
      php-version: "8.1"
`)
	model, err := ParseBytes(yamlContent)
	if err != nil {
		t.Fatalf("unexpected error parsing V1: %v", err)
	}
	if model.SourceVersion != 1 {
		t.Errorf("expected SourceVersion=1, got %d", model.SourceVersion)
	}
	if len(model.Workspaces) != 1 {
		t.Fatalf("expected 1 workspace, got %d", len(model.Workspaces))
	}
	ws := model.Workspaces["default"]
	if ws == nil {
		t.Fatal("expected 'default' workspace")
	}
	if ws.Destination != "docker" {
		t.Errorf("expected Destination='docker', got %q", ws.Destination)
	}
	if ws.Domain != "app.local" {
		t.Errorf("expected Domain='app.local', got %q", ws.Domain)
	}
	if ws.App.Type != "symfony" {
		t.Errorf("expected App.Type='symfony', got %q", ws.App.Type)
	}
	if ws.App.ApplicationPath != "../application" {
		t.Errorf("expected App.ApplicationPath='../application', got %q", ws.App.ApplicationPath)
	}
	if ws.App.DocumentRoot != "public" {
		t.Errorf("expected App.DocumentRoot='public', got %q", ws.App.DocumentRoot)
	}
	if ws.App.Entrypoint != "public/index.php" {
		t.Errorf("expected App.Entrypoint='public/index.php', got %q", ws.App.Entrypoint)
	}
	if ws.App.PHPVersion != "8.1" {
		t.Errorf("expected App.PHPVersion='8.1', got %q", ws.App.PHPVersion)
	}
}

func TestParseV1FixtureFile(t *testing.T) {
	model, err := Parse(filepath.Join("testdata", "v1_config.yaml"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if model.SourceVersion != 1 {
		t.Errorf("expected SourceVersion=1, got %d", model.SourceVersion)
	}

	// The fixture has 3 workspaces: default, dev, prod
	if len(model.Workspaces) != 3 {
		t.Fatalf("expected 3 workspaces, got %d", len(model.Workspaces))
	}

	// Check "default" workspace (docker)
	def, ok := model.Workspaces["default"]
	if !ok {
		t.Fatal("expected 'default' workspace")
	}
	if def.Destination != "docker" {
		t.Errorf("expected Destination='docker', got %q", def.Destination)
	}
	if def.Domain != "www.tf-stater.local" {
		t.Errorf("expected Domain='www.tf-stater.local', got %q", def.Domain)
	}
	if def.App.Type != "symfony" {
		t.Errorf("expected App.Type='symfony', got %q", def.App.Type)
	}
	if def.App.ApplicationPath != "../application" {
		t.Errorf("expected App.ApplicationPath='../application', got %q", def.App.ApplicationPath)
	}
	if def.App.DocumentRoot != "public" {
		t.Errorf("expected App.DocumentRoot='public', got %q", def.App.DocumentRoot)
	}
	if def.App.Entrypoint != "public/index.php" {
		t.Errorf("expected App.Entrypoint='public/index.php', got %q", def.App.Entrypoint)
	}
	if def.App.PHPVersion != "8.1" {
		t.Errorf("expected App.PHPVersion='8.1', got %q", def.App.PHPVersion)
	}

	// Check "dev" workspace (aws → aws-lambda)
	dev, ok := model.Workspaces["dev"]
	if !ok {
		t.Fatal("expected 'dev' workspace")
	}
	if dev.Destination != "aws-lambda" {
		t.Errorf("expected Destination='aws-lambda', got %q", dev.Destination)
	}
	if dev.Domain != "www.123456.apigw.aws.com" {
		t.Errorf("expected Domain='www.123456.apigw.aws.com', got %q", dev.Domain)
	}
	// Dev has dynamodb as a service
	if dev.Services == nil {
		t.Fatal("expected dev workspace to have services")
	}
	dynamo, ok := dev.Services["dynamodb"]
	if !ok {
		t.Fatal("expected 'dynamodb' service in dev workspace")
	}
	if !dynamo.Enabled {
		t.Error("expected dynamodb.Enabled=true")
	}
	if dynamo.Options["name"] != "plop" {
		t.Errorf("expected dynamodb name='plop', got %q", dynamo.Options["name"])
	}

	// Check "prod" workspace (aws → aws-lambda, uses YAML anchor *modules)
	prod, ok := model.Workspaces["prod"]
	if !ok {
		t.Fatal("expected 'prod' workspace")
	}
	if prod.Destination != "aws-lambda" {
		t.Errorf("expected Destination='aws-lambda', got %q", prod.Destination)
	}
	if prod.Domain != "www.tf-stater.com" {
		t.Errorf("expected Domain='www.tf-stater.com', got %q", prod.Domain)
	}
	// Prod uses *modules anchor from default, so should have same function-php config
	if prod.App.Entrypoint != "public/index.php" {
		t.Errorf("expected App.Entrypoint='public/index.php' (from anchor), got %q", prod.App.Entrypoint)
	}
	if prod.App.PHPVersion != "8.1" {
		t.Errorf("expected App.PHPVersion='8.1' (from anchor), got %q", prod.App.PHPVersion)
	}
}

func TestParseV1ProviderMapping(t *testing.T) {
	yamlContent := []byte(`myws:
  provider: aws
  domain: example.com
  modules:
    function-php:
      name: test
      handler: index.php
`)
	model, err := ParseBytes(yamlContent)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ws := model.Workspaces["myws"]
	if ws.Destination != "aws-lambda" {
		t.Errorf("expected 'aws' mapped to 'aws-lambda', got %q", ws.Destination)
	}
}

func TestParseV1EmptyModules(t *testing.T) {
	yamlContent := []byte(`simple:
  provider: docker
  domain: test.local
`)
	model, err := ParseBytes(yamlContent)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ws := model.Workspaces["simple"]
	if ws.Destination != "docker" {
		t.Errorf("expected Destination='docker', got %q", ws.Destination)
	}
	// No modules → empty app config
	if ws.App.Type != "" {
		t.Errorf("expected empty App.Type with no modules, got %q", ws.App.Type)
	}
}


func TestParseBytesInvalidYAML(t *testing.T) {
	yaml := []byte(`{invalid yaml: [`)
	_, err := ParseBytes(yaml)
	if err == nil {
		t.Fatal("expected error for invalid YAML, got nil")
	}
}

func TestParseBytesUnsupportedVersion(t *testing.T) {
	yaml := []byte(`version: 99
workspaces:
  dev:
    destination: docker
`)
	_, err := ParseBytes(yaml)
	if err == nil {
		t.Fatal("expected error for unsupported version, got nil")
	}
	errMsg := err.Error()
	if !contains(errMsg, "unsupported") {
		t.Errorf("expected error mentioning unsupported version, got: %s", errMsg)
	}
}

func TestParseBytesEmptyWorkspaces(t *testing.T) {
	yaml := []byte(`version: 2
workspaces:
`)
	_, err := ParseBytes(yaml)
	if err == nil {
		t.Fatal("expected error for empty workspaces, got nil")
	}
}

func TestParseFileNotFound(t *testing.T) {
	_, err := Parse("/nonexistent/path/config.yaml")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestParseBytesV2MinimalWorkspace(t *testing.T) {
	yaml := []byte(`version: 2
workspaces:
  staging:
    destination: aws-lambda
    domain: staging.example.com
    app:
      type: php-api
`)
	model, err := ParseBytes(yaml)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ws := model.Workspaces["staging"]
	if ws.Name != "staging" {
		t.Errorf("expected Name='staging', got %q", ws.Name)
	}
	// No services or workers — should be nil
	if ws.Services != nil {
		t.Errorf("expected nil Services, got %v", ws.Services)
	}
	if ws.Workers != nil {
		t.Errorf("expected nil Workers, got %v", ws.Workers)
	}
}

func TestParseBytesV2WithServiceOptions(t *testing.T) {
	yaml := []byte(`version: 2
workspaces:
  local:
    destination: docker
    domain: app.local
    app:
      type: symfony
    services:
      postgres:
        enabled: true
        options:
          version: "15"
          persistence: "true"
`)
	model, err := ParseBytes(yaml)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	pg := model.Workspaces["local"].Services["postgres"]
	if !pg.Enabled {
		t.Error("expected postgres.Enabled=true")
	}
	if pg.Options["version"] != "15" {
		t.Errorf("expected postgres version='15', got %q", pg.Options["version"])
	}
}

func TestParseV2FileFromDisk(t *testing.T) {
	// Write a temp file and parse it
	dir := t.TempDir()
	path := filepath.Join(dir, "yoimachi.yaml")
	content := []byte(`version: 2
workspaces:
  test:
    destination: docker
    domain: test.local
    app:
      type: symfony
      runtime: frankenphp
`)
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	model, err := Parse(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if model.SourceVersion != 2 {
		t.Errorf("expected SourceVersion=2, got %d", model.SourceVersion)
	}
	if model.Workspaces["test"].Domain != "test.local" {
		t.Errorf("expected Domain='test.local', got %q", model.Workspaces["test"].Domain)
	}
}

// contains checks if s contains substr (simple helper to avoid importing strings).
func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
