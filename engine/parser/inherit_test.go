package parser

import (
	"strings"
	"testing"

	engine "github.com/yoimachi/engine"
)

func TestResolveInheritance_SimpleOverride(t *testing.T) {
	yaml := []byte(`version: 2
workspaces:
  base:
    destination: docker
    domain: app.local
    app:
      type: symfony
      runtime: frankenphp
      application_path: ../application
      document_root: public
      entrypoint: public/index.php
      php_version: "8.3"
    services:
      postgres:
        enabled: true
    env:
      APP_ENV: dev
      DB_HOST: localhost

  prod:
    inherits: base
    destination: aws-lambda
    domain: app.example.com
    app:
      runtime: bref-php
    env:
      APP_ENV: prod
`)
	model, err := ParseBytes(yaml)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	prod := model.Workspaces["prod"]

	// Child overrides
	if prod.Destination != "aws-lambda" {
		t.Errorf("expected Destination='aws-lambda', got %q", prod.Destination)
	}
	if prod.Domain != "app.example.com" {
		t.Errorf("expected Domain='app.example.com', got %q", prod.Domain)
	}
	if prod.App.Runtime != "bref-php" {
		t.Errorf("expected App.Runtime='bref-php', got %q", prod.App.Runtime)
	}

	// Inherited from parent
	if prod.App.Type != "symfony" {
		t.Errorf("expected App.Type='symfony' (inherited), got %q", prod.App.Type)
	}
	if prod.App.ApplicationPath != "../application" {
		t.Errorf("expected App.ApplicationPath='../application' (inherited), got %q", prod.App.ApplicationPath)
	}
	if prod.App.DocumentRoot != "public" {
		t.Errorf("expected App.DocumentRoot='public' (inherited), got %q", prod.App.DocumentRoot)
	}
	if prod.App.Entrypoint != "public/index.php" {
		t.Errorf("expected App.Entrypoint='public/index.php' (inherited), got %q", prod.App.Entrypoint)
	}
	if prod.App.PHPVersion != "8.3" {
		t.Errorf("expected App.PHPVersion='8.3' (inherited), got %q", prod.App.PHPVersion)
	}

	// Env: child overrides APP_ENV, inherits DB_HOST
	if prod.Env["APP_ENV"] != "prod" {
		t.Errorf("expected APP_ENV='prod', got %q", prod.Env["APP_ENV"])
	}
	if prod.Env["DB_HOST"] != "localhost" {
		t.Errorf("expected DB_HOST='localhost' (inherited), got %q", prod.Env["DB_HOST"])
	}

	// Services: inherited from parent
	pg, ok := prod.Services["postgres"]
	if !ok {
		t.Fatal("expected 'postgres' service inherited from parent")
	}
	if !pg.Enabled {
		t.Error("expected postgres.Enabled=true (inherited)")
	}

	// Inherits should be cleared after resolution
	if prod.Inherits != "" {
		t.Errorf("expected Inherits='' after resolution, got %q", prod.Inherits)
	}
}

func TestResolveInheritance_MultiLevel(t *testing.T) {
	yaml := []byte(`version: 2
workspaces:
  base:
    destination: docker
    domain: base.local
    app:
      type: symfony
      runtime: frankenphp
      php_version: "8.3"
    env:
      APP_ENV: dev

  staging:
    inherits: base
    domain: staging.example.com
    env:
      APP_ENV: staging

  prod:
    inherits: staging
    destination: aws-lambda
    domain: prod.example.com
    app:
      runtime: bref-php
    env:
      APP_ENV: prod
`)
	model, err := ParseBytes(yaml)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	prod := model.Workspaces["prod"]

	// prod overrides destination
	if prod.Destination != "aws-lambda" {
		t.Errorf("expected Destination='aws-lambda', got %q", prod.Destination)
	}
	// prod overrides domain
	if prod.Domain != "prod.example.com" {
		t.Errorf("expected Domain='prod.example.com', got %q", prod.Domain)
	}
	// prod overrides runtime
	if prod.App.Runtime != "bref-php" {
		t.Errorf("expected App.Runtime='bref-php', got %q", prod.App.Runtime)
	}
	// Inherited from base (through staging)
	if prod.App.Type != "symfony" {
		t.Errorf("expected App.Type='symfony' (inherited from base), got %q", prod.App.Type)
	}
	if prod.App.PHPVersion != "8.3" {
		t.Errorf("expected App.PHPVersion='8.3' (inherited from base), got %q", prod.App.PHPVersion)
	}
	// prod overrides APP_ENV
	if prod.Env["APP_ENV"] != "prod" {
		t.Errorf("expected APP_ENV='prod', got %q", prod.Env["APP_ENV"])
	}

	// staging should also be resolved
	staging := model.Workspaces["staging"]
	if staging.Destination != "docker" {
		t.Errorf("expected staging Destination='docker' (inherited from base), got %q", staging.Destination)
	}
	if staging.Domain != "staging.example.com" {
		t.Errorf("expected staging Domain='staging.example.com', got %q", staging.Domain)
	}
	if staging.App.Type != "symfony" {
		t.Errorf("expected staging App.Type='symfony' (inherited from base), got %q", staging.App.Type)
	}
	if staging.Inherits != "" {
		t.Errorf("expected staging Inherits='' after resolution, got %q", staging.Inherits)
	}
}

func TestResolveInheritance_CycleDetection(t *testing.T) {
	model := &engine.NormalizedModel{
		SourceVersion: 2,
		Workspaces: map[string]*engine.NormalizedWorkspace{
			"a": {Name: "a", Inherits: "b", Destination: "docker"},
			"b": {Name: "b", Inherits: "a", Destination: "docker"},
		},
	}

	err := ResolveInheritance(model)
	if err == nil {
		t.Fatal("expected cycle detection error, got nil")
	}

	ye, ok := err.(*engine.YoimachiError)
	if !ok {
		t.Fatalf("expected YoimachiError, got %T: %v", err, err)
	}
	if ye.Code != "CYCLE_DETECTED" {
		t.Errorf("expected Code='CYCLE_DETECTED', got %q", ye.Code)
	}
	if !strings.Contains(ye.Message, "circular inheritance") {
		t.Errorf("expected message containing 'circular inheritance', got %q", ye.Message)
	}
}

func TestResolveInheritance_MissingParent(t *testing.T) {
	model := &engine.NormalizedModel{
		SourceVersion: 2,
		Workspaces: map[string]*engine.NormalizedWorkspace{
			"prod": {Name: "prod", Inherits: "staging", Destination: "aws-lambda"},
		},
	}

	err := ResolveInheritance(model)
	if err == nil {
		t.Fatal("expected missing parent error, got nil")
	}

	ye, ok := err.(*engine.YoimachiError)
	if !ok {
		t.Fatalf("expected YoimachiError, got %T: %v", err, err)
	}
	if ye.Code != "PARENT_NOT_FOUND" {
		t.Errorf("expected Code='PARENT_NOT_FOUND', got %q", ye.Code)
	}
	if !strings.Contains(ye.Message, "staging") {
		t.Errorf("expected message mentioning 'staging', got %q", ye.Message)
	}
	if !strings.Contains(ye.Message, "does not exist") {
		t.Errorf("expected message mentioning 'does not exist', got %q", ye.Message)
	}
}

func TestResolveInheritance_ServiceWorkerEnvMerging(t *testing.T) {
	yaml := []byte(`version: 2
workspaces:
  base:
    destination: docker
    domain: app.local
    app:
      type: symfony
    services:
      postgres:
        enabled: true
      redis:
        enabled: true
    workers:
      messenger:
        replicas: 2
    env:
      APP_ENV: dev
      DB_HOST: localhost
      REDIS_HOST: localhost

  child:
    inherits: base
    services:
      postgres:
        enabled: false
      memcached:
        enabled: true
    workers:
      scheduler:
        replicas: 1
    env:
      APP_ENV: prod
      NEW_VAR: value
`)
	model, err := ParseBytes(yaml)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	child := model.Workspaces["child"]

	// Services: child overrides postgres, inherits redis, adds memcached
	if child.Services["postgres"].Enabled {
		t.Error("expected postgres.Enabled=false (child override)")
	}
	if !child.Services["redis"].Enabled {
		t.Error("expected redis.Enabled=true (inherited)")
	}
	if !child.Services["memcached"].Enabled {
		t.Error("expected memcached.Enabled=true (child addition)")
	}

	// Workers: child adds scheduler, inherits messenger
	if child.Workers["messenger"].Replicas != 2 {
		t.Errorf("expected messenger.Replicas=2 (inherited), got %d", child.Workers["messenger"].Replicas)
	}
	if child.Workers["scheduler"].Replicas != 1 {
		t.Errorf("expected scheduler.Replicas=1 (child), got %d", child.Workers["scheduler"].Replicas)
	}

	// Env: child overrides APP_ENV, inherits DB_HOST and REDIS_HOST, adds NEW_VAR
	if child.Env["APP_ENV"] != "prod" {
		t.Errorf("expected APP_ENV='prod', got %q", child.Env["APP_ENV"])
	}
	if child.Env["DB_HOST"] != "localhost" {
		t.Errorf("expected DB_HOST='localhost' (inherited), got %q", child.Env["DB_HOST"])
	}
	if child.Env["REDIS_HOST"] != "localhost" {
		t.Errorf("expected REDIS_HOST='localhost' (inherited), got %q", child.Env["REDIS_HOST"])
	}
	if child.Env["NEW_VAR"] != "value" {
		t.Errorf("expected NEW_VAR='value', got %q", child.Env["NEW_VAR"])
	}
}

func TestResolveInheritance_NoInheritance(t *testing.T) {
	yaml := []byte(`version: 2
workspaces:
  local:
    destination: docker
    domain: app.local
    app:
      type: symfony
  prod:
    destination: aws-lambda
    domain: app.example.com
    app:
      type: symfony
`)
	model, err := ParseBytes(yaml)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Both workspaces should be unchanged
	if model.Workspaces["local"].Destination != "docker" {
		t.Errorf("expected local Destination='docker', got %q", model.Workspaces["local"].Destination)
	}
	if model.Workspaces["prod"].Destination != "aws-lambda" {
		t.Errorf("expected prod Destination='aws-lambda', got %q", model.Workspaces["prod"].Destination)
	}
}

func TestResolveInheritance_ThreeWayCycle(t *testing.T) {
	model := &engine.NormalizedModel{
		SourceVersion: 2,
		Workspaces: map[string]*engine.NormalizedWorkspace{
			"a": {Name: "a", Inherits: "b"},
			"b": {Name: "b", Inherits: "c"},
			"c": {Name: "c", Inherits: "a"},
		},
	}

	err := ResolveInheritance(model)
	if err == nil {
		t.Fatal("expected cycle detection error for 3-way cycle, got nil")
	}

	ye, ok := err.(*engine.YoimachiError)
	if !ok {
		t.Fatalf("expected YoimachiError, got %T: %v", err, err)
	}
	if ye.Code != "CYCLE_DETECTED" {
		t.Errorf("expected Code='CYCLE_DETECTED', got %q", ye.Code)
	}
}
