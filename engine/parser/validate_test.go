package parser

import (
	"testing"

	engine "github.com/yoimachi/engine"
)

func TestValidate_ValidModel(t *testing.T) {
	model := &engine.NormalizedModel{
		SourceVersion: 2,
		Workspaces: map[string]*engine.NormalizedWorkspace{
			"local": {
				Name:        "local",
				Destination: "docker",
				Domain:      "app.local",
				App: engine.AppConfig{
					Type:    "symfony",
					Runtime: "frankenphp",
				},
			},
		},
	}

	errs := Validate(model)
	if len(errs) != 0 {
		t.Errorf("expected 0 errors, got %d: %+v", len(errs), errs)
	}
}

func TestValidate_MissingDestination(t *testing.T) {
	model := &engine.NormalizedModel{
		SourceVersion: 2,
		Workspaces: map[string]*engine.NormalizedWorkspace{
			"local": {
				Name:   "local",
				Domain: "app.local",
				App: engine.AppConfig{
					Type: "symfony",
				},
			},
		},
	}

	errs := Validate(model)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error, got %d: %+v", len(errs), errs)
	}
	e := errs[0]
	if e.Path != "workspaces.local.destination" {
		t.Errorf("expected path 'workspaces.local.destination', got %q", e.Path)
	}
	if e.Workspace != "local" {
		t.Errorf("expected workspace 'local', got %q", e.Workspace)
	}
	if e.Got != "" {
		t.Errorf("expected Got='', got %q", e.Got)
	}
	if e.Expected != "one of: docker, aws-lambda" {
		t.Errorf("expected Expected='one of: docker, aws-lambda', got %q", e.Expected)
	}
}

func TestValidate_MissingAppType(t *testing.T) {
	model := &engine.NormalizedModel{
		SourceVersion: 2,
		Workspaces: map[string]*engine.NormalizedWorkspace{
			"prod": {
				Name:        "prod",
				Destination: "aws-lambda",
				Domain:      "app.example.com",
			},
		},
	}

	errs := Validate(model)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error, got %d: %+v", len(errs), errs)
	}
	e := errs[0]
	if e.Path != "workspaces.prod.app.type" {
		t.Errorf("expected path 'workspaces.prod.app.type', got %q", e.Path)
	}
	if e.Workspace != "prod" {
		t.Errorf("expected workspace 'prod', got %q", e.Workspace)
	}
	if e.Got != "" {
		t.Errorf("expected Got='', got %q", e.Got)
	}
}

func TestValidate_InvalidDestination(t *testing.T) {
	model := &engine.NormalizedModel{
		SourceVersion: 2,
		Workspaces: map[string]*engine.NormalizedWorkspace{
			"staging": {
				Name:        "staging",
				Destination: "gcp-cloud-run",
				Domain:      "staging.example.com",
				App: engine.AppConfig{
					Type: "symfony",
				},
			},
		},
	}

	errs := Validate(model)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error, got %d: %+v", len(errs), errs)
	}
	e := errs[0]
	if e.Path != "workspaces.staging.destination" {
		t.Errorf("expected path 'workspaces.staging.destination', got %q", e.Path)
	}
	if e.Got != "gcp-cloud-run" {
		t.Errorf("expected Got='gcp-cloud-run', got %q", e.Got)
	}
	if e.Expected != "one of: docker, aws-lambda" {
		t.Errorf("expected Expected='one of: docker, aws-lambda', got %q", e.Expected)
	}
}

func TestValidate_InvalidAppType(t *testing.T) {
	model := &engine.NormalizedModel{
		SourceVersion: 2,
		Workspaces: map[string]*engine.NormalizedWorkspace{
			"local": {
				Name:        "local",
				Destination: "docker",
				App: engine.AppConfig{
					Type: "django",
				},
			},
		},
	}

	errs := Validate(model)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error, got %d: %+v", len(errs), errs)
	}
	e := errs[0]
	if e.Path != "workspaces.local.app.type" {
		t.Errorf("expected path 'workspaces.local.app.type', got %q", e.Path)
	}
	if e.Got != "django" {
		t.Errorf("expected Got='django', got %q", e.Got)
	}
}

func TestValidate_MultipleErrorsSinglePass(t *testing.T) {
	model := &engine.NormalizedModel{
		SourceVersion: 2,
		Workspaces: map[string]*engine.NormalizedWorkspace{
			"local": {
				Name:   "local",
				Domain: "app.local",
				// Missing destination AND app.type
			},
			"prod": {
				Name:        "prod",
				Destination: "invalid-dest",
				App: engine.AppConfig{
					Type: "invalid-type",
				},
			},
		},
	}

	errs := Validate(model)
	// local: missing destination + missing app.type = 2
	// prod: invalid destination + invalid app.type = 2
	if len(errs) != 4 {
		t.Fatalf("expected 4 errors (all collected in single pass), got %d: %+v", len(errs), errs)
	}

	// Verify we have errors for both workspaces
	workspaces := make(map[string]int)
	for _, e := range errs {
		workspaces[e.Workspace]++
	}
	if workspaces["local"] != 2 {
		t.Errorf("expected 2 errors for 'local', got %d", workspaces["local"])
	}
	if workspaces["prod"] != 2 {
		t.Errorf("expected 2 errors for 'prod', got %d", workspaces["prod"])
	}
}

func TestValidate_InheritedModelValid(t *testing.T) {
	// Simulate a model after inheritance resolution:
	// prod inherited from local, so all fields are filled in.
	model := &engine.NormalizedModel{
		SourceVersion: 2,
		Workspaces: map[string]*engine.NormalizedWorkspace{
			"local": {
				Name:        "local",
				Destination: "docker",
				Domain:      "app.local",
				App: engine.AppConfig{
					Type:       "symfony",
					Runtime:    "frankenphp",
					PHPVersion: "8.3",
				},
			},
			"prod": {
				Name:        "prod",
				Inherits:    "", // cleared after resolution
				Destination: "aws-lambda",
				Domain:      "app.example.com",
				App: engine.AppConfig{
					Type:       "symfony",  // inherited
					Runtime:    "bref-php", // overridden
					PHPVersion: "8.3",      // inherited
				},
			},
		},
	}

	errs := Validate(model)
	if len(errs) != 0 {
		t.Errorf("expected 0 errors for inherited model, got %d: %+v", len(errs), errs)
	}
}

func TestValidate_NilModel(t *testing.T) {
	errs := Validate(nil)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error for nil model, got %d", len(errs))
	}
	if errs[0].Message != "model is nil" {
		t.Errorf("expected 'model is nil' message, got %q", errs[0].Message)
	}
}

func TestValidate_AllValidDestinations(t *testing.T) {
	for _, dest := range []string{"docker", "aws-lambda"} {
		model := &engine.NormalizedModel{
			SourceVersion: 2,
			Workspaces: map[string]*engine.NormalizedWorkspace{
				"test": {
					Name:        "test",
					Destination: dest,
					App:         engine.AppConfig{Type: "symfony"},
				},
			},
		}
		errs := Validate(model)
		if len(errs) != 0 {
			t.Errorf("destination %q should be valid, got errors: %+v", dest, errs)
		}
	}
}

func TestValidate_AllValidAppTypes(t *testing.T) {
	for _, appType := range []string{"symfony", "laravel", "php-api"} {
		model := &engine.NormalizedModel{
			SourceVersion: 2,
			Workspaces: map[string]*engine.NormalizedWorkspace{
				"test": {
					Name:        "test",
					Destination: "docker",
					App:         engine.AppConfig{Type: appType},
				},
			},
		}
		errs := Validate(model)
		if len(errs) != 0 {
			t.Errorf("app type %q should be valid, got errors: %+v", appType, errs)
		}
	}
}
