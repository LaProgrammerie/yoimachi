package parser

import (
	"fmt"

	engine "github.com/yoimachi/engine"
)

// Valid MVP destinations.
var validDestinations = map[string]bool{
	"docker":     true,
	"aws-lambda": true,
}

// Valid MVP app types.
var validAppTypes = map[string]bool{
	"symfony": true,
	"laravel": true,
	"php-api": true,
}

// Validate checks the structural consistency of a NormalizedModel.
// Returns all validation errors found in a single pass.
// Should be called after inheritance resolution.
func Validate(model *engine.NormalizedModel) []engine.ValidationError {
	var errs []engine.ValidationError

	if model == nil {
		errs = append(errs, engine.ValidationError{
			Path:    "",
			Message: "model is nil",
		})
		return errs
	}

	for name, ws := range model.Workspaces {
		errs = append(errs, validateWorkspace(name, ws)...)
	}

	return errs
}

// validateWorkspace validates a single workspace and returns all errors found.
func validateWorkspace(name string, ws *engine.NormalizedWorkspace) []engine.ValidationError {
	var errs []engine.ValidationError

	// Workspace name must be non-empty
	if name == "" {
		errs = append(errs, engine.ValidationError{
			Path:      "workspaces.<empty>",
			Message:   "workspace name must not be empty",
			Workspace: name,
		})
	}

	if ws == nil {
		errs = append(errs, engine.ValidationError{
			Path:      fmt.Sprintf("workspaces.%s", name),
			Message:   fmt.Sprintf("workspace '%s' is nil", name),
			Workspace: name,
		})
		return errs
	}

	// destination is required and must be a valid MVP value
	destPath := fmt.Sprintf("workspaces.%s.destination", name)
	if ws.Destination == "" {
		errs = append(errs, engine.ValidationError{
			Path:      destPath,
			Message:   "missing required field: destination",
			Expected:  "one of: docker, aws-lambda",
			Got:       "",
			Workspace: name,
		})
	} else if !validDestinations[ws.Destination] {
		errs = append(errs, engine.ValidationError{
			Path:      destPath,
			Message:   fmt.Sprintf("invalid destination: %q", ws.Destination),
			Expected:  "one of: docker, aws-lambda",
			Got:       ws.Destination,
			Workspace: name,
		})
	}

	// app.type is required and must be a valid MVP value
	appTypePath := fmt.Sprintf("workspaces.%s.app.type", name)
	if ws.App.Type == "" {
		errs = append(errs, engine.ValidationError{
			Path:      appTypePath,
			Message:   "missing required field: app.type",
			Expected:  "one of: symfony, laravel, php-api",
			Got:       "",
			Workspace: name,
		})
	} else if !validAppTypes[ws.App.Type] {
		errs = append(errs, engine.ValidationError{
			Path:      appTypePath,
			Message:   fmt.Sprintf("invalid app type: %q", ws.App.Type),
			Expected:  "one of: symfony, laravel, php-api",
			Got:       ws.App.Type,
			Workspace: name,
		})
	}

	return errs
}
